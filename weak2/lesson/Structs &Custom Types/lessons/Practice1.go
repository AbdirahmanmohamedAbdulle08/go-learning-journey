package main

import "fmt"

type Person struct {
	name  string
	age   int
	grade string
}

func main() {
	person1 := Person{
		name:  "Ahmed",
		age:   25,
		grade: "A",
	}
	fmt.Println(person1.name)
	fmt.Println(person1.age)
	fmt.Println(person1.grade)
}
