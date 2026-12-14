package main

import "fmt"

func counter() func() int {
	count := 0
	return func() int {
		count++
		return count
	}
}
func main() {
	myCounter := counter()
	fmt.Println(myCounter())
	fmt.Println(myCounter())
	fmt.Println(myCounter())
}
