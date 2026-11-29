package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func main() {
	fmt.Println("===== STUDENT MANAGEMENT SYSTEM =====\n")
	s1 := NewStudent(101, "Ahmed", 22, "B", 85)
	s2 := NewStudent(102, "Ali", 24, "B", 65)
	s3 := NewStudent(103, "Mohamed", 21, "C", 40)
	s1.UpdateGrade("A")
	students := []Student{s1, s2, s3}
	for _, student := range students {
		student.Display()
	}
	jsonData, err := json.MarshalIndent(students, "", "  ")
	if err != nil {
		fmt.Println("error :", err)
		return
	}
	err = os.WriteFile("students.json", jsonData, 0644)
	if err != nil {
		fmt.Println("error when write file json:", err)
		return
	}
	fmt.Println("Students saved successfully!")
}
