package main

import (
	"encoding/json"
	"fmt"
	"os"
)

type Student struct {
	Name  string
	Age   int
	Grade string
}

func main() {
	student := Student{
		Name:  "Ahmed",
		Age:   22,
		Grade: "A",
	}
	jsonData, err := json.MarshalIndent(student, "", "  ")
	if err != nil {
		fmt.Println("Khalad ayaa dhacay marka JSON la samaynayay:", err)
		return
	}
	err = os.WriteFile("student.json", jsonData, 0644)
	if err != nil {
		fmt.Println("Khalad ayaa dhacay marka faylka la qorayay:", err)
		return
	}
	fmt.Println("Student saved successfully")
}
