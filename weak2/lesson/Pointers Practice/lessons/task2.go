// Task 2: Pointer Mutation
package main

import "fmt"

func main() {
	age := 23
	fmt.Println("before:", age)
	changeAge(&age)
	fmt.Println("after", age)

}
func changeAge(p *int) {
	*p = 25
}
