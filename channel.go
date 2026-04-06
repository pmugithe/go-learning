package main

import (
	"fmt"
	"time"
)

func selectDemo() {

	//make channels
	channel1 := make(chan string)
	channel2 := make(chan string)

	go func() {
		time.Sleep(300 * time.Millisecond)
		channel1 <- "Channel 1 is code ready!"
	}()

	go func() {
		time.Sleep(100 * time.Millisecond)
		channel2 <- "Channel 2 is code ready!"
	}()

	// Select channel whichever
	select {
	case msg := <-channel1:
		fmt.Println("Channel 1 is first:", msg)
	case msg := <-channel2:
		fmt.Println("Channel 2 is  first:", msg) // this will be selected — 100ms first!
	}
}

func RunChannel() {
	selectDemo()
}
