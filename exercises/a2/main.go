package main

import "fmt"

func main() {
	ids := make(chan int)
	go func() { ids <- 42 }()
	fmt.Println(<-ids)
	ch := make(chan int)
	go func() {
		for _, id := range []int{42, 7, 0, 18, 23, 51} {
			ch <- id
		}
	}()
	for i := range 6 {
		if i > 0 {
			fmt.Print(" ")
		}
		fmt.Print(<-ch)
	}
	fmt.Println()
}
