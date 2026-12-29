package main

import (
	"fmt"
	"sync"
)

func withMutex() int {
	var mu sync.Mutex
	var wg sync.WaitGroup
	n := 0
	for range 2 {
		wg.Go(func() {
			for range 10000 {
				mu.Lock()
				n++
				mu.Unlock()
			}
		})
	}
	wg.Wait()
	return n
}

func withChannel() int {
	totals := make(chan int)
	var wg sync.WaitGroup
	for range 2 {
		wg.Go(func() {
			local := 0
			for range 10000 {
				local++
			}
			totals <- local
		})
	}
	total := 0
	for range 2 {
		total += <-totals
	}
	wg.Wait()
	return total
}

func main() {
	fmt.Println("mutex:", withMutex())
	fmt.Println("channel:", withChannel())
}
