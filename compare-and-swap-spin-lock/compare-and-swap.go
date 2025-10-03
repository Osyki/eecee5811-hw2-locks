package main

import (
	"sync/atomic"
	"time"
	"fmt"
	"sync"
)

// Compare-and-swap spin lock structure
type Lock struct {
	flag uint32
}

// Initialize the lock
func (lock *Lock) Init() {
	atomic.StoreUint32(&lock.flag, 0) // set to unlocked state
}

// Acquire the lock
func (lock *Lock) Lock() {
	for !atomic.CompareAndSwapUint32(&lock.flag, 0, 1) {
		// spin-wait, do nothing until the lock is acquired
	}
}

// Release the lock
func (lock *Lock) Unlock() {
	atomic.StoreUint32(&lock.flag, 0) // set to unlocked state
}

// Example usage
func main() { 	
	// Get time for performance measurement
	start := time.Now() 
	defer func() {
		fmt.Println("Execution time:", time.Since(start))
	}()
	
	// Number of goroutines and increments
	const numGoroutines = 10
	const incrementsPerGoroutine = 100000

	// Shared counter and lock
	var counter uint32
	var lock Lock
	lock.Init() // Initialize the lock

	// WaitGroup to wait for all goroutines to finish
	var wg sync.WaitGroup
	wg.Add(numGoroutines)
	
	// Start goroutines
	for i := 0; i < numGoroutines; i++ {
		go func() {
			defer wg.Done() // Signal that this goroutine is done
			for j := 0; j < incrementsPerGoroutine; j++ {
				lock.Lock() // Acquire the lock
				counter++ // Critical section
				fmt.Println("Thread: ", i, "Counter:", counter) // Print current counter value for tracking
				lock.Unlock()
			}
		}()
	}

	wg.Wait() // Wait for all goroutines to finish
	fmt.Println("Final counter value:", counter) // Print the final counter value
	fmt.Println("Expected counter value:", numGoroutines*incrementsPerGoroutine) // Print the expected counter value
}