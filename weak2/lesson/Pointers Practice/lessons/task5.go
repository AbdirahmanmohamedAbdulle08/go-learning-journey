package main

import "fmt"

func main() {
	var p *int
	if p == nil {
		fmt.Println("this pointer is nill")
	} else {
		fmt.Println("this pointer is not nill")
	}
}
