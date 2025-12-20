package bouncemanager

import (
	"sync"
)

var (
	instance *BounceManager
	once     sync.Once
	mu       sync.RWMutex
)

// BounceManager determines whether function execution requests should be rejected
// based on server state. It provides a centralized mechanism for bounce decisions
// and tracks execution metrics for future bounce logic.
type BounceManager struct {
	// Future: Add state/metrics fields here for bounce logic
}

// CreateBounceManager initializes the BounceManager singleton instance.
// This should be called once during server initialization.
func CreateBounceManager() *BounceManager {
	once.Do(func() {
		instance = &BounceManager{}
	})
	return instance
}

// GetBounceManager returns the BounceManager singleton instance.
// Panics if the singleton has not been initialized (should never happen in normal operation).
func GetBounceManager() *BounceManager {
	mu.RLock()
	defer mu.RUnlock()
	if instance == nil {
		panic("BounceManager not initialized - call CreateBounceManager() first")
	}
	return instance
}

// Bounce determines whether a function execution request should be rejected.
// It receives all environment variables that will be passed to the function
// (excluding SRV_ prefixed variables which are server-provided).
// Returns true if the request should be bounced, false otherwise.
// Returns a bounce message (empty string if no bounce).
func (bm *BounceManager) Bounce(envVars map[string]string) (bool, string) {

	// Initial implementation: always return false (no bounce)
	// Future: Implement bounce logic based on server state, load, maintenance mode, etc.
	_ = envVars // Suppress unused variable warning for now

	return false, ""
}

// Update adjusts counts or metrics based on function execution.
// It receives all environment variables that were passed to the function
// (excluding SRV_ prefixed variables which are server-provided).
// This is called after function execution regardless of success or failure.
func (bm *BounceManager) Update(envVars map[string]string) {
	// Initial implementation: placeholder for future metric tracking
	// Future: Track execution metrics for bounce logic
	_ = envVars // Suppress unused variable warning for now
}

