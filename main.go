package main

import "fmt"

// greeting returns the message the program prints on start.
func greeting() string {
	return "Hello from Go"
}

func main() {
	fmt.Println(greeting())
}
