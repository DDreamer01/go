package main

import "fmt"

func add(x int, y int) int {
	return x + y
}

func subt(a int, b int) int {
	return a - b
}

func main() {
	fmt.Println(add(12, 50))
	fmt.Println(subt(100, 35))
}
