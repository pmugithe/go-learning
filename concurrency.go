package main

import (
	"fmt"
	"sync"
)

func WriteCode(name string, ch chan string, wg *sync.WaitGroup) {
	defer wg.Done()
	fmt.Printf("%s write code and send it to review\n", name)
	ch <- fmt.Sprintf("%s code review sent!", name)
}

func RunConcurrency() {
	developers := []string{"Pradeep", "Ravi", "Suresh", "Lakshmi"}

	// Buffered channel — 4 items hold and no wait
	ch := make(chan string, 4)

	var wg sync.WaitGroup

	//  concurrent writes
	// Add go routines to wait group
	for _, dev := range developers {
		wg.Add(1)
		go WriteCode(dev, ch, &wg)
	}

	// Once go routines are done, close
	go func() {
		wg.Wait()
		close(ch) // closes channel and don't accept any more
	}()

	// get channel results out
	for result := range ch {
		fmt.Println("Review:", result)
	}

	fmt.Println("Reviews are completed!")
}
