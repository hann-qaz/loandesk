package main

import (
	"fmt"
	"sync"
)

func withMutex() int {
	var wg sync.WaitGroup
	var mu sync.Mutex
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
	ch := make(chan int)
	for range 2 {
		go func() {
			local := 0
			for range 10000 {
				local++
			}
			ch <- local
		}()
	}
	return <-ch + <-ch
}
func main() { fmt.Println("mutex:", withMutex()); fmt.Println("channel:", withChannel()) }
