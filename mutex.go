package main

import (
	"fmt"
	"sync"
)

func MutexDemo() {
	fmt.Print("Mutex Demo")

	// Problem — if two goroutines modify the same variable
	// Race condition will raise —  very dangerous!

	// Race condition example — WRONG
	count := 0
	var wg sync.WaitGroup

	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			count++ // ❌ dangerous! rendu goroutines oka sariga modify chesthe
		}()
	}

	wg.Wait()
	fmt.Println("Count:", count) // 1000 raadu! random number vastuundi
}
