package main

import "fmt"

func add(a, b int) int {
	return a + b
}
func main() {
	myfunc := add
	result := myfunc(10, 20)
	fmt.Println(result)
}
