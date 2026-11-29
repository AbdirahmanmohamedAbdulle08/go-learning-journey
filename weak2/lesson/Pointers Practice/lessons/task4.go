package main

import "fmt"

func main() {
	x := 10
	p := &x
	q := p
	*q = 30
	fmt.Println("this is a x value:", x)
	fmt.Println("this is a p value:", *p)
	fmt.Println("this is a q value:", *q)

}
