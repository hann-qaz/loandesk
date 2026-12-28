package main

import "fmt"

func produce(done <-chan struct{}) <-chan int {
	ch := make(chan int)
	go func() {
		defer close(ch)
		for i := 1; ; i++ {
			select {
			case ch <- i:
			case <-done:
				return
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
	}
	fmt.Println("producer stopped")
}
