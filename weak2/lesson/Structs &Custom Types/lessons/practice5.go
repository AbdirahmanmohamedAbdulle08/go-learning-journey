package main

import "fmt"

type Student struct {
	name  string
	age   int
	grade string
}

func NewStudent(name string, age int, grade string) Student {
	return Student{
		name:  name,
		age:   age,
		grade: grade,
	}
}

func main() {
	s := NewStudent("Amina", 19, "A")
	fmt.Printf("Name: %s, Age: %d, Grade: %s\n", s.name, s.age, s.grade)
}
