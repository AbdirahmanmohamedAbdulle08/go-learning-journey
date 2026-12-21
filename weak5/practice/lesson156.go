package main

import "fmt"

type Employee struct {
	Name   string
	Salary float64
}

func calculateSalary(emp Employee, ch chan string) {
	bonus := emp.Salary * 0.10
	netSalary := emp.Salary + bonus
	result := fmt.Sprintf("Shaqaalaha: %s | Mushaharka rasmiga ah (10%% bonus): $%.2f", emp.Name, netSalary)
	ch <- result
}

func main() {
	employees := []Employee{
		{Name: "Axmed Cali", Salary: 1200.00},
		{Name: "Faadumo Maxamed", Salary: 1500.00},
		{Name: "Cumar Xasan", Salary: 950.00},
	}

	resultChannel := make(chan string)

	for _, emp := range employees {
		go calculateSalary(emp, resultChannel)
	}

	for i := 0; i < len(employees); i++ {
		fmt.Println(<-resultChannel)
	}
}
