package scheduler

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sync"
	"syscall"
	"time"

	"trezo-funk/internal/config"
	"trezo-funk/internal/database"
)

const (
	fileCleanupInterval = 90 * time.Second
	fileMaxAge          = 5 * time.Minute
)

// ProcessRunner interface for starting processes
type ProcessRunner interface {
	StartProcess(ctx context.Context, functionID int, functionName string, binaryData []byte, envVars map[string]string) error
}

// ProcessScheduler monitors long-running processes and restarts them if they fail.
type ProcessScheduler struct {
	db            database.ProcessManager
	processRunner ProcessRunner
	config        *config.Config
	started       bool
	mu            sync.Mutex
}

// New creates a new ProcessScheduler instance.
func New(db database.ProcessManager, processRunner ProcessRunner, cfg *config.Config) *ProcessScheduler {
	return &ProcessScheduler{
		db:            db,
		processRunner: processRunner,
		config:        cfg,
	}
}

// Start begins the scheduler in a background goroutine.
// It runs periodically (default 30 seconds) to check process health.
// Use context cancellation for graceful shutdown.
func (ps *ProcessScheduler) Start(ctx context.Context) error {
	ps.mu.Lock()
	if ps.started {
		ps.mu.Unlock()
		return fmt.Errorf("scheduler already started")
	}
	ps.started = true
	ps.mu.Unlock()

	go ps.run(ctx)
	return nil
}

// run is the main scheduler loop that runs in a background goroutine.
func (ps *ProcessScheduler) run(ctx context.Context) {
	processTicker := time.NewTicker(30 * time.Second)
	defer processTicker.Stop()

	cleanupTicker := time.NewTicker(fileCleanupInterval)
	defer cleanupTicker.Stop()

	log.Println("Process scheduler started")

	// Run initial checks immediately
	ps.checkProcesses(ctx)
	ps.cleanupOldFiles(ctx)

	// Run periodic checks
	for {
		select {
		case <-ctx.Done():
			log.Println("Process scheduler shutting down")
			return
		case <-processTicker.C:
			ps.checkProcesses(ctx)
		case <-cleanupTicker.C:
			ps.cleanupOldFiles(ctx)
		}
	}
}

// checkProcesses queries all enabled processes and starts/restarts them as needed.
// It handles both stopped processes (no PID) and running processes (has PID).
// Disabled processes (enabled=false) are excluded from monitoring.
func (ps *ProcessScheduler) checkProcesses(ctx context.Context) {
	// Query all enabled process functions (running or stopped)
	processes, err := ps.db.GetAllProcessFunctions(ctx)
	if err != nil {
		log.Printf("Failed to query process functions: %v", err)
		return
	}

	if len(processes) == 0 {
		return
	}

	log.Printf("Checking %d long-running processes", len(processes))

	maxProcessTry := ps.config.Server.MaxProcessTry
	if maxProcessTry == 0 {
		maxProcessTry = 10 // Default if not set
	}

	for _, pf := range processes {
		if pf.PID == nil {
			// Process is stopped but enabled - start it
			log.Printf("Process for function '%s' (ID: %d) is stopped, starting it", pf.Name, pf.ID)

			// Check restart count against limit
			if pf.RestartCount >= maxProcessTry {
				log.Printf("Function '%s' (ID: %d) has exceeded max restart attempts (%d), disabling process", pf.Name, pf.ID, maxProcessTry)
				// Disable the process instead of clearing PID (since PID is already NULL)
				if err := ps.db.SetProcessEnabled(ctx, pf.ID, false); err != nil {
					log.Printf("Failed to disable process for function %d: %v", pf.ID, err)
				}
				continue
			}

			// Increment restart count
			if err := ps.db.IncrementRestartCount(ctx, pf.ID); err != nil {
				log.Printf("Failed to increment restart count for function %d: %v", pf.ID, err)
				continue
			}

			// Start the process
			log.Printf("Starting process for function '%s' (ID: %d, restart count: %d)", pf.Name, pf.ID, pf.RestartCount+1)
			if err := ps.processRunner.StartProcess(ctx, pf.ID, pf.Name, pf.Binary, pf.EnvVars); err != nil {
				log.Printf("Failed to start process for function '%s' (ID: %d): %v", pf.Name, pf.ID, err)
			} else {
				log.Printf("Successfully started process for function '%s' (ID: %d)", pf.Name, pf.ID)
			}
			continue
		}

		// Process has PID - check if it's still running
		if !ps.isProcessRunning(*pf.PID) {
			log.Printf("Process %d (function '%s', ID: %d) is not running", *pf.PID, pf.Name, pf.ID)

			// Check restart count against limit
			if pf.RestartCount >= maxProcessTry {
				log.Printf("Function '%s' (ID: %d) has exceeded max restart attempts (%d), disabling process", pf.Name, pf.ID, maxProcessTry)
				// Disable the process and clear PID
				if err := ps.db.SetProcessEnabled(ctx, pf.ID, false); err != nil {
					log.Printf("Failed to disable process for function %d: %v", pf.ID, err)
				}
				if err := ps.db.ClearProcessPID(ctx, pf.ID); err != nil {
					log.Printf("Failed to clear PID for function %d: %v", pf.ID, err)
				}
				continue
			}

			// Increment restart count
			if err := ps.db.IncrementRestartCount(ctx, pf.ID); err != nil {
				log.Printf("Failed to increment restart count for function %d: %v", pf.ID, err)
				continue
			}

			// Restart the process
			log.Printf("Restarting process for function '%s' (ID: %d, restart count: %d)", pf.Name, pf.ID, pf.RestartCount+1)
			if err := ps.processRunner.StartProcess(ctx, pf.ID, pf.Name, pf.Binary, pf.EnvVars); err != nil {
				log.Printf("Failed to restart process for function '%s' (ID: %d): %v", pf.Name, pf.ID, err)
			} else {
				log.Printf("Successfully restarted process for function '%s' (ID: %d)", pf.Name, pf.ID)
			}
		}
	}
}

// isProcessRunning checks if a process with the given PID is still running.
// Uses syscall.Kill with signal 0, which doesn't actually send a signal
// but returns an error if the process doesn't exist.
func (ps *ProcessScheduler) isProcessRunning(pid int) bool {
	err := syscall.Kill(pid, 0)
	if err == nil {
		return true
	}
	// ESRCH means "no such process"
	if err == syscall.ESRCH {
		return false
	}
	// EPERM means process exists but we don't have permission (still running)
	if err == syscall.EPERM {
		return true
	}
	// Other errors - assume process doesn't exist
	return false
}

// cleanupOldFiles removes files from the files directory that are older than fileMaxAge.
// It uses filesystem modification time (mtime) for accurate age determination.
func (ps *ProcessScheduler) cleanupOldFiles(ctx context.Context) {
	filesDir := ps.config.ResolveFilesDir()

	info, err := os.Stat(filesDir)
	if err != nil {
		if os.IsNotExist(err) {
			return
		}
		log.Printf("Failed to stat files directory: %v", err)
		return
	}

	if !info.IsDir() {
		log.Printf("Files path exists but is not a directory: %s", filesDir)
		return
	}

	entries, err := os.ReadDir(filesDir)
	if err != nil {
		log.Printf("Failed to read files directory: %v", err)
		return
	}

	now := time.Now()
	deletedCount := 0
	registered := map[string]struct{}{}
	if paths, err := ps.db.ListUserFilePaths(ctx); err != nil {
		log.Printf("Failed to list registered user files: %v", err)
	} else {
		for _, p := range paths {
			registered[p] = struct{}{}
		}
	}

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		filePath := filepath.Join(filesDir, entry.Name())
		if _, ok := registered[filePath]; ok {
			continue
		}

		fileInfo, err := entry.Info()
		if err != nil {
			log.Printf("Failed to get file info for %s: %v", filePath, err)
			continue
		}

		fileAge := now.Sub(fileInfo.ModTime())
		if fileAge > fileMaxAge {
			if err := os.Remove(filePath); err != nil {
				log.Printf("Failed to delete old file %s: %v", filePath, err)
			} else {
				deletedCount++
			}
		}
	}

	if deletedCount > 0 {
		log.Printf("Cleaned up %d old file(s) from files directory", deletedCount)
	}
}
