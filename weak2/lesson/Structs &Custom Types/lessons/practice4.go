package main

import "fmt"

type Student struct {
	name string
	age  int
}

func (s *Student) HaveBirthday() {
	s.age++
}

func main() {
	student := Student{
		name: "Cali",
		age:  20,
	}

	fmt.Println("before:", student.age)

	student.HaveBirthday()

	fmt.Println("after :", student.age)
}
