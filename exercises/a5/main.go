package main

import "fmt"

func produce(done <-chan struct{}) <-chan int {
	ch := make(chan int)
	go func() {
		defer close(ch)
		for n := 1; ; n++ {
			select {
			case <-done:
				return
			case ch <- n:
			}
		}
	}()
	return ch
}

func main() {
	done := make(chan struct{})
	ch := produce(done)

	for range 3 {
		fmt.Println(<-ch)
	}

	close(done)
	for range ch {
		// Discard any in-flight values until the producer closes ch.
	}
	fmt.Println("producer stopped")
}
