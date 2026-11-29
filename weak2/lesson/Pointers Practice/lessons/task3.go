package main

import "fmt"

func changeValue(x int) {
	x = 50
}
func changePointer(x *int) {
	*x = 50
}
func main() {
	a := 10
	b := 10
	changeValue(a)
	changePointer(&b)
	fmt.Println(a)
	fmt.Println(b)

}
