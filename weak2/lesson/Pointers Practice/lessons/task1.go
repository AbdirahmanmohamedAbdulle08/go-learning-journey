package main

import "fmt"

func main() {
	x := 10
	P := &x
	fmt.Println(x)
	fmt.Println(P)
	fmt.Println(*P)
}
