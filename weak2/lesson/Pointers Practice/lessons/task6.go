package main

import "fmt"

func increase(p *int) {
	*p = *p + 10
}
func main() {
	number := 20
	increase(&number)
	fmt.Println(number)
}
