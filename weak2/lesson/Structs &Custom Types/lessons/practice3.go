package main

import "fmt"

type student struct {
	name string
	age  int
}

func (s student) Introduce() {
	fmt.Printf("My name is %s and I am %d years old.\n", s.name, s.age)
}

func main() {
	student := student{
		name: "Axmed",
		age:  21,
	}

	student.Introduce()
}
