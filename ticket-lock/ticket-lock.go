package main

import (
	"sync/atomic"
	"time"
	"fmt"
	"sync"
)

// Ticket lock structure
type Lock struct { 
	ticket uint32
	turn   uint32
}

// Initialize the lock
func (lock *Lock) Init() {
	atomic.StoreUint32(&lock.ticket, 0) // set to initial ticket number
	atomic.StoreUint32(&lock.turn, 0) // set to initial turn number
}

// Acquire the lock
func (lock *Lock) Lock() {
	myTurn := atomic.AddUint32(&lock.ticket, 1) - 1 // get my ticket number
	for {
		if atomic.LoadUint32(&lock.turn) == myTurn { // check if it's my turn
			return
		}
		// spin wait
	}
}

// Release the lock
func (lock *Lock) Unlock() {
	atomic.AddUint32(&lock.turn, 1) // move to the next turn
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
