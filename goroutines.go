package main

import (
	"fmt"
	"sync"
)
func main() {
	// WaitGroup is a counter that lets wait for goroutines to finish
	// standard go package for coordinating goroutines

	var wg sync.WaitGroup
	for i:=1;i<=3;i++ {
		// increases counter 
		wg.Add(1)
		go sayHello(i, &wg)
	}
	// blocks until reaches 0
	wg.Wait()
	fmt.Println("workers finished!")
}
// wg is passed by reference so we have exact number of goroutines executed
func sayHello(id int, wg *sync.WaitGroup){
	// decreases counter (wg)
	defer wg.Done()
	fmt.Printf("Worker %d says Hello GOOGLE!!!! \n", id)
}
// Worker 3 says Hello GOOGLE!!!! 
// Worker 2 says Hello GOOGLE!!!! 
// Worker 1 says Hello GOOGLE!!!!