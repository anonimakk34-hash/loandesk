package main

import (
	"fmt"
	"sync"
)

func main() {
	var wg sync.WaitGroup

	// (a) Keep the channel unbuffered by sending from another goroutine.
	ids := make(chan int)
	wg.Go(func() {
		ids <- 42
	})
	fmt.Println(<-ids)
	wg.Wait()

	// (b) Send the six snapshot IDs on another unbuffered channel without closing it.
	snapshot := []int{42, 7, 0, 18, 23, 51}
	stream := make(chan int)
	wg.Go(func() {
		for _, id := range snapshot {
			stream <- id
		}
	})
	for i := range len(snapshot) {
		if i > 0 {
			fmt.Print(" ")
		}
		fmt.Print(<-stream)
	}
	fmt.Println()
	wg.Wait()
}
