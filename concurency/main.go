package main

import (
	"fmt"
	"time"
)

func greet(phrase string) {
	fmt.Println(">", phrase)
}

func slowGreet(phrase string, done chan bool) {
	time.Sleep(3 * time.Second)
	fmt.Println("$", phrase)
	done <- true
}

func main() {
	done := make(chan bool)

	// go greet("Hello, World!")
	go slowGreet("Hello from Universe!", done)
	// go greet("Nice to hear you!")

	<-done
}
