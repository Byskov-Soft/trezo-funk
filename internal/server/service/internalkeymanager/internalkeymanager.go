package internalkeymanager

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"sync"
	"time"
)

const (
	// poolSize is the fixed size of the key pool
	poolSize = 50
	// keyLength is the length of each key in bytes (64 hex characters = 32 bytes)
	keyLength = 32
)

// KeyEntry represents a single key in the pool with its state
type KeyEntry struct {
	Key         string
	Locked      bool
	FunctionID  int
	FunctionName string
	CreatedAt   time.Time
}

// InternalKeyManager manages a pool of internal keys for function-to-function calls.
// Keys are cryptographically secure random strings that are automatically injected
// into function executions as INTERNAL_KEY environment variable.
type InternalKeyManager struct {
	mu   sync.RWMutex
	keys []*KeyEntry
}

// New creates a new InternalKeyManager instance with a pool of keys.
func New() *InternalKeyManager {
	ikm := &InternalKeyManager{
		keys: make([]*KeyEntry, 0, poolSize),
	}

	// Initialize pool with unlocked keys
	for i := 0; i < poolSize; i++ {
		key := ikm.generateKey()
		ikm.keys = append(ikm.keys, &KeyEntry{
			Key:       key,
			Locked:    false,
			CreatedAt: time.Now(),
		})
	}

	return ikm
}

// generateKey generates a cryptographically secure random key (64-character hex string).
func (ikm *InternalKeyManager) generateKey() string {
	bytes := make([]byte, keyLength)
	if _, err := rand.Read(bytes); err != nil {
		// This should never happen, but if it does, use a fallback
		panic(fmt.Sprintf("failed to generate random key: %v", err))
	}
	return hex.EncodeToString(bytes)
}

// GetKey retrieves a key for a function execution.
// It handles orphaned key cleanup and returns the oldest available unlocked key.
// The key is locked and associated with the function ID/name.
func (ikm *InternalKeyManager) GetKey(functionID int, functionName string) (string, error) {
	ikm.mu.Lock()
	defer ikm.mu.Unlock()

	// First, check for and remove any orphaned keys for this function
	ikm.cleanupOrphanedKey(functionID, functionName)

	// Find the oldest unlocked key
	var oldestKey *KeyEntry
	var oldestIndex int = -1
	oldestTime := time.Now()

	for i, key := range ikm.keys {
		if !key.Locked {
			if oldestIndex == -1 || key.CreatedAt.Before(oldestTime) {
				oldestKey = key
				oldestIndex = i
				oldestTime = key.CreatedAt
			}
		}
	}

	if oldestKey == nil {
		// All keys are locked - this shouldn't happen in normal operation
		// but we'll generate a new key as a fallback
		newKey := ikm.generateKey()
		oldestKey = &KeyEntry{
			Key:       newKey,
			Locked:    false,
			CreatedAt: time.Now(),
		}
		ikm.keys = append(ikm.keys, oldestKey)
	}

	// Lock the key and associate it with the function
	oldestKey.Locked = true
	oldestKey.FunctionID = functionID
	oldestKey.FunctionName = functionName

	return oldestKey.Key, nil
}

// ReleaseKey unlocks a key, making it available for reuse.
func (ikm *InternalKeyManager) ReleaseKey(key string) {
	ikm.mu.Lock()
	defer ikm.mu.Unlock()

	for _, keyEntry := range ikm.keys {
		if keyEntry.Key == key {
			keyEntry.Locked = false
			keyEntry.FunctionID = 0
			keyEntry.FunctionName = ""
			return
		}
	}
}

// cleanupOrphanedKey removes any locked key associated with the given function ID/name
// and replaces it with a new unlocked key to maintain pool size.
func (ikm *InternalKeyManager) cleanupOrphanedKey(functionID int, functionName string) {
	for i, key := range ikm.keys {
		if key.Locked && (key.FunctionID == functionID || key.FunctionName == functionName) {
			// Found orphaned key - remove it and replace with new unlocked key
			newKey := ikm.generateKey()
			ikm.keys[i] = &KeyEntry{
				Key:       newKey,
				Locked:    false,
				CreatedAt: time.Now(),
			}
			return
		}
	}
}

// ValidateKey validates an internal key for use in calling internal functions.
// It searches the key pool for a matching key and checks if it's locked.
// Only locked keys (currently in use by running functions) are considered valid.
// The key remains in the pool and locked until the function completes and releases it,
// allowing the same function to make multiple function-to-function calls.
// Returns true if the key is valid (found and locked), false otherwise.
func (ikm *InternalKeyManager) ValidateKey(key string) (bool, error) {
	ikm.mu.Lock()
	defer ikm.mu.Unlock()

	// Search for the key in the pool
	for _, keyEntry := range ikm.keys {
		if keyEntry.Key == key {
			// Key found - check if it's locked
			if !keyEntry.Locked {
				// Key is unlocked - suspicious, may have been leaked or stolen
				return false, nil
			}

			// Key is valid (found and locked) - return true without removing it
			// The key remains locked until the function completes and releases it
			return true, nil
		}
	}

	// Key not found in pool
	return false, nil
}

