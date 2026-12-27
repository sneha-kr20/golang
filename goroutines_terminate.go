package main

import (
	"fmt"

)
func main() {
	// main terminate before goroutine could execute
	go sayHello()
	fmt.Println("Hello from main")
}
func sayHello(){
	fmt.Println("Hello GOOGLE!")
}
// output -> Hello from main