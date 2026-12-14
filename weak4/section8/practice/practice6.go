package main

import "fmt"

func sum(num ...int) {
	total := 0
	for _, value := range num {
		total += value
	}
	fmt.Println(total)
}
func main() {
	sum(1, 2, 3, 4, 5)
	sum(10, 20)
	sum(100, 200, 300)
}
