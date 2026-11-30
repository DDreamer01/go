package main

import "fmt"

func main() {
	defer fmt.Println("Potter")
	fmt.Println("Harry")
}
