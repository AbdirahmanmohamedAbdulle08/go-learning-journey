package main

import (
	"fmt"
)

type Employee struct {
	ID     int
	Name   string
	Salary float64
}

func processEmployee(emp Employee, resultCh chan Employee, errCh chan error) {
	if emp.Salary <= 0 {
		errCh <- fmt.Errorf("Waa la diiday [ID: %d - %s]: Mushaharku ($%.2f) waa inuu ka badnaadaa eber", emp.ID, emp.Name, emp.Salary)
		return
	}

	resultCh <- emp
}

func main() {
	defer fmt.Println("\n--- Dhammaan processing-kii shaqaalaha wuu dhammaaday ---")

	employees := []Employee{
		{ID: 101, Name: "Abdirahman", Salary: 1500.00},
		{ID: 102, Name: "Hodan", Salary: 0.00},
		{ID: 103, Name: "Mustafe", Salary: 1250.50},
	}

	resultChannel := make(chan Employee)
	errorChannel := make(chan error)

	for _, emp := range employees {
		go processEmployee(emp, resultChannel, errorChannel)
	}

	var totalSalary float64

	for i := 0; i < len(employees); i++ {
		select {
		case validEmp := <-resultChannel:
			fmt.Printf("Waa la aqbalay [ID: %d - %s]: Mushaharka waa $%.2f\n", validEmp.ID, validEmp.Name, validEmp.Salary)
			totalSalary += validEmp.Salary
		case err := <-errorChannel:
			fmt.Println(err)
		}
	}

	fmt.Printf("\nWadarta guud ee mushaharka shaqaalaha la aqbalay: $%.2f\n", totalSalary)
}
