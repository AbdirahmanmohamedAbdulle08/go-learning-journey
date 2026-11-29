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
	person2 := Person{
		name:  "ali",
		age:   24,
		grade: "b",
	}
	fmt.Println(person1.name, "-", person1.age, "-", person1.grade)
	fmt.Println(person2.name, "-", person2.age, "-", person2.grade)
}
