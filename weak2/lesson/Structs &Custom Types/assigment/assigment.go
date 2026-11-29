package main

import "fmt"

type Score int

type Student struct {
	ID    int
	Name  string
	Age   int
	Grade string
	Score Score
}

func NewStudent(id int, name string, age int, grade string, score Score) Student {
	return Student{
		ID:    id,
		Name:  name,
		Age:   age,
		Grade: grade,
		Score: score,
	}
}

func (s Score) IsPassed() bool {
	return s >= 50
}

func (s *Student) UpdateGrade(newGrade string) {
	s.Grade = newGrade
}

func (s Student) Display() {
	fmt.Printf("Student ID: %d\n", s.ID)
	fmt.Printf("Name: %s\n", s.Name)
	fmt.Printf("Age: %d\n", s.Age)
	fmt.Printf("Grade: %s\n", s.Grade)
	fmt.Printf("Score: %d\n", s.Score)
	fmt.Printf("Passed: %v\n\n", s.Score.IsPassed())
}
