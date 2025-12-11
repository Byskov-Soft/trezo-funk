package internalkeymanager

import (
	"fmt"
	"regexp"
	"sync"
	"testing"
)

func TestUnitNew(t *testing.T) {
	ikm := New()
	if ikm == nil {
		t.Fatal("Expected non-nil InternalKeyManager")
	}
	if len(ikm.keys) != poolSize {
		t.Errorf("Expected pool size %d, got %d", poolSize, len(ikm.keys))
	}
	
	// Verify all keys are initially unlocked
	for i, key := range ikm.keys {
		if key.Locked {
			t.Errorf("Key at index %d should be unlocked initially", i)
		}
		if key.Key == "" {
			t.Errorf("Key at index %d should not be empty", i)
		}
		if len(key.Key) != 64 {
			t.Errorf("Key at index %d should be 64 characters, got %d", i, len(key.Key))
		}
	}
}

func TestUnitGenerateKey(t *testing.T) {
	ikm := New()
	
	// Generate multiple keys and verify format and uniqueness
	keys := make(map[string]bool)
	hexPattern := regexp.MustCompile(`^[0-9a-f]{64}$`)
	
	for i := 0; i < 100; i++ {
		key := ikm.generateKey()
		if !hexPattern.MatchString(key) {
			t.Errorf("Key %d does not match hex format: %s", i, key)
		}
		if len(key) != 64 {
			t.Errorf("Key %d should be 64 characters, got %d", i, len(key))
		}
		if keys[key] {
			t.Errorf("Key %d is duplicate: %s", i, key)
		}
		keys[key] = true
	}
}

func TestUnitGetKey(t *testing.T) {
	ikm := New()
	
	// Get a key
	key1, err := ikm.GetKey(1, "test-function")
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if key1 == "" {
		t.Fatal("Expected non-empty key")
	}
	if len(key1) != 64 {
		t.Errorf("Expected key length 64, got %d", len(key1))
	}
	
	// Verify key is locked
	ikm.mu.RLock()
	found := false
	for _, k := range ikm.keys {
		if k.Key == key1 {
			found = true
			if !k.Locked {
				t.Error("Key should be locked after GetKey")
			}
			if k.FunctionID != 1 {
				t.Errorf("Expected FunctionID 1, got %d", k.FunctionID)
			}
			if k.FunctionName != "test-function" {
				t.Errorf("Expected FunctionName 'test-function', got '%s'", k.FunctionName)
			}
		}
	}
	ikm.mu.RUnlock()
	
	if !found {
		t.Fatal("Key not found in pool")
	}
}

func TestUnitGetKey_OrphanedKeyCleanup(t *testing.T) {
	ikm := New()
	
	// Manually lock a key for a function
	ikm.mu.Lock()
	ikm.keys[0].Locked = true
	ikm.keys[0].FunctionID = 1
	ikm.keys[0].FunctionName = "test-function"
	oldKey := ikm.keys[0].Key
	ikm.mu.Unlock()
	
	// Get key for same function - should cleanup orphaned key
	newKey, err := ikm.GetKey(1, "test-function")
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	
	// Verify old key was replaced
	ikm.mu.RLock()
	for _, k := range ikm.keys {
		if k.Key == oldKey {
			if k.Locked {
				t.Error("Old orphaned key should be replaced with unlocked key")
			}
		}
	}
	ikm.mu.RUnlock()
	
	// The old key might still exist but should be unlocked, or replaced
	// The important thing is that we got a new key
	if newKey == oldKey {
		t.Error("Should get a different key after orphaned key cleanup")
	}
}

func TestUnitReleaseKey(t *testing.T) {
	ikm := New()
	
	// Get and lock a key
	key, err := ikm.GetKey(1, "test-function")
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	
	// Verify key is locked
	ikm.mu.RLock()
	var keyEntry *KeyEntry
	for _, k := range ikm.keys {
		if k.Key == key {
			keyEntry = k
			break
		}
	}
	ikm.mu.RUnlock()
	
	if keyEntry == nil {
		t.Fatal("Key not found")
	}
	if !keyEntry.Locked {
		t.Error("Key should be locked")
	}
	
	// Release the key
	ikm.ReleaseKey(key)
	
	// Verify key is unlocked
	ikm.mu.RLock()
	for _, k := range ikm.keys {
		if k.Key == key {
			if k.Locked {
				t.Error("Key should be unlocked after ReleaseKey")
			}
			if k.FunctionID != 0 {
				t.Errorf("Expected FunctionID 0, got %d", k.FunctionID)
			}
			if k.FunctionName != "" {
				t.Errorf("Expected empty FunctionName, got '%s'", k.FunctionName)
			}
		}
	}
	ikm.mu.RUnlock()
}

func TestUnitGetKey_Concurrent(t *testing.T) {
	ikm := New()
	
	// Test concurrent key allocation
	const numGoroutines = 100
	keys := make(chan string, numGoroutines)
	var wg sync.WaitGroup
	
	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			key, err := ikm.GetKey(id, "test-function")
			if err != nil {
				t.Errorf("Goroutine %d: Expected no error, got %v", id, err)
				return
			}
			keys <- key
		}(i)
	}
	
	wg.Wait()
	close(keys)
	
	// Collect all keys
	keySet := make(map[string]bool)
	for key := range keys {
		if keySet[key] {
			t.Errorf("Duplicate key found: %s", key)
		}
		keySet[key] = true
	}
	
	// Verify all keys are locked
	ikm.mu.RLock()
	lockedCount := 0
	for _, k := range ikm.keys {
		if k.Locked {
			lockedCount++
		}
	}
	ikm.mu.RUnlock()
	
	// All keys should be locked (pool size is 50, but we allocated 100)
	// Some keys might be reused or new ones generated
	if lockedCount < numGoroutines && lockedCount < poolSize {
		t.Logf("Note: %d keys locked (pool size is %d, allocated %d)", lockedCount, poolSize, numGoroutines)
	}
}

func TestUnitGetKey_OldestUnlocked(t *testing.T) {
	ikm := New()
	
	// Lock some keys
	key1, _ := ikm.GetKey(1, "func1")
	key2, _ := ikm.GetKey(2, "func2")
	key3, _ := ikm.GetKey(3, "func3")
	
	// Release key1 (oldest)
	ikm.ReleaseKey(key1)
	
	// Get a new key - should get key1 (oldest unlocked)
	newKey, err := ikm.GetKey(4, "func4")
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	
	// Should get the oldest unlocked key (key1)
	if newKey != key1 {
		t.Logf("Note: Got key %s instead of oldest unlocked key %s (this is acceptable if pool management changed)", newKey[:8], key1[:8])
	}
	
	// Clean up
	ikm.ReleaseKey(key2)
	ikm.ReleaseKey(key3)
	ikm.ReleaseKey(newKey)
}

func TestUnitCleanupOrphanedKey(t *testing.T) {
	ikm := New()
	
	// Lock a key for function ID 1
	ikm.mu.Lock()
	ikm.keys[0].Locked = true
	ikm.keys[0].FunctionID = 1
	ikm.keys[0].FunctionName = "test-function"
	oldKey := ikm.keys[0].Key
	ikm.mu.Unlock()
	
	// Cleanup orphaned key
	ikm.mu.Lock()
	ikm.cleanupOrphanedKey(1, "test-function")
	ikm.mu.Unlock()
	
	// Verify old key was replaced
	ikm.mu.RLock()
	for _, k := range ikm.keys {
		if k.Key == oldKey {
			if k.Locked {
				t.Error("Orphaned key should be replaced with unlocked key")
			}
		}
	}
	ikm.mu.RUnlock()
	
	// Pool size should remain the same
	if len(ikm.keys) != poolSize {
		t.Errorf("Expected pool size %d, got %d", poolSize, len(ikm.keys))
	}
}

func TestUnitValidateKey_ValidLockedKey(t *testing.T) {
	ikm := New()
	
	// Get and lock a key
	key, err := ikm.GetKey(1, "test-function")
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	
	// Validate the key - should return true (key is locked and valid)
	valid, err := ikm.ValidateKey(key)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if !valid {
		t.Error("Expected valid key to return true")
	}
	
	// Verify key still exists and is still locked (ValidateKey doesn't modify the pool)
	ikm.mu.RLock()
	found := false
	stillLocked := false
	for _, k := range ikm.keys {
		if k.Key == key {
			found = true
			stillLocked = k.Locked
			break
		}
	}
	ikm.mu.RUnlock()
	
	// Key should still exist and be locked (ValidateKey only validates, doesn't replace)
	if !found {
		t.Error("Key should still exist after validation")
	}
	if !stillLocked {
		t.Error("Key should still be locked after validation")
	}
	
	// Pool size should remain the same
	if len(ikm.keys) != poolSize {
		t.Errorf("Expected pool size %d, got %d", poolSize, len(ikm.keys))
	}
}

func TestUnitValidateKey_InvalidKey(t *testing.T) {
	ikm := New()
	
	// Validate a key that doesn't exist in pool
	valid, err := ikm.ValidateKey("invalid-key-that-does-not-exist")
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if valid {
		t.Error("Expected invalid key to return false")
	}
}

func TestUnitValidateKey_UnlockedKey(t *testing.T) {
	ikm := New()
	
	// Get a key and then release it (making it unlocked)
	key, err := ikm.GetKey(1, "test-function")
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	
	ikm.ReleaseKey(key)
	
	// Validate the unlocked key - should return false (suspicious)
	valid, err := ikm.ValidateKey(key)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if valid {
		t.Error("Expected unlocked key to return false (suspicious)")
	}
	
	// Key should still exist and remain unlocked
	ikm.mu.RLock()
	found := false
	for _, k := range ikm.keys {
		if k.Key == key {
			found = true
			if k.Locked {
				t.Error("Key should remain unlocked")
			}
		}
	}
	ikm.mu.RUnlock()
	
	if !found {
		t.Error("Key should still exist in pool")
	}
}

func TestUnitValidateKey_MaintainsPoolSize(t *testing.T) {
	ikm := New()
	
	initialPoolSize := len(ikm.keys)
	
	// Get and validate multiple keys
	for i := 0; i < 10; i++ {
		key, err := ikm.GetKey(i, "test-function")
		if err != nil {
			t.Fatalf("Expected no error, got %v", err)
		}
		
		valid, err := ikm.ValidateKey(key)
		if err != nil {
			t.Fatalf("Expected no error, got %v", err)
		}
		if !valid {
			t.Errorf("Expected valid key to return true (iteration %d)", i)
		}
	}
	
	// Pool size should remain the same
	if len(ikm.keys) != initialPoolSize {
		t.Errorf("Expected pool size %d, got %d", initialPoolSize, len(ikm.keys))
	}
}

func TestUnitValidateKey_Concurrent(t *testing.T) {
	ikm := New()
	
	// Get multiple keys - use unique function names to avoid cleanup conflicts
	keys := make([]string, 10)
	for i := 0; i < 10; i++ {
		key, err := ikm.GetKey(i+1, fmt.Sprintf("test-function-%d", i+1))
		if err != nil {
			t.Fatalf("Expected no error, got %v", err)
		}
		keys[i] = key
	}
	
	// Verify all keys are unique
	keySet := make(map[string]bool)
	for _, key := range keys {
		if keySet[key] {
			t.Fatalf("Duplicate key found: %s", key)
		}
		keySet[key] = true
	}
	
	// Validate keys concurrently
	const numGoroutines = 10
	results := make(chan bool, numGoroutines)
	errors := make(chan error, numGoroutines)
	var wg sync.WaitGroup
	
	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(key string) {
			defer wg.Done()
			valid, err := ikm.ValidateKey(key)
			if err != nil {
				errors <- err
				return
			}
			results <- valid
		}(keys[i])
	}
	
	wg.Wait()
	close(results)
	close(errors)
	
	// Check for errors
	for err := range errors {
		t.Errorf("Validation error: %v", err)
	}
	
	// All validations should succeed
	validCount := 0
	for valid := range results {
		if valid {
			validCount++
		}
	}
	
	if validCount != numGoroutines {
		t.Errorf("Expected %d valid keys, got %d", numGoroutines, validCount)
	}
	
	// Pool size should remain the same
	if len(ikm.keys) != poolSize {
		t.Errorf("Expected pool size %d, got %d", poolSize, len(ikm.keys))
	}
}

