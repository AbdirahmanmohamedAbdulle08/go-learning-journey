package main

import "fmt"

type Employee struct {
	Name        string
	BasicSalary float64
	Bonus       float64
}

func calculateTotalSalary(emp Employee) float64 {
	return emp.BasicSalary + emp.Bonus
}

func calculateAverage(salaries ...float64) float64 {
	if len(salaries) == 0 {
		return 0
	}
	var sum float64
	for _, salary := range salaries {
		sum += salary
	}
	return sum / float64(len(salaries))
}

func getMultiplier(factor float64) func(float64) float64 {
	return func(salary float64) float64 {
		return salary * factor
	}
}

func salaryTracker() func(float64) float64 {
	total := 0.0
	return func(salary float64) float64 {
		total += salary
		return total
	}
}

func factorial(n int) int {
	if n <= 1 {
		return 1
	}
	return n * factorial(n-1)
}

func main() {
	emp := Employee{
		Name:        "Ahmed",
		BasicSalary: 500,
		Bonus:       100,
	}

	totalSalary := calculateTotalSalary(emp)

	calculateTax := func(amount float64) float64 {
		return amount * 0.10
	}
	tax := calculateTax(totalSalary)
	netSalary := totalSalary - tax

	fmt.Println("===== EMPLOYEE SALARY CALCULATOR =====")
	fmt.Printf("Employee Name: %s\n", emp.Name)
	fmt.Printf("Basic Salary: $%.0f\n", emp.BasicSalary)
	fmt.Printf("Bonus: $%.0f\n", emp.Bonus)
	fmt.Printf("Total Salary: $%.0f\n", totalSalary)
	fmt.Printf("Tax (10%%): $%.0f\n", tax)
	fmt.Printf("Net Salary: $%.0f\n\n", netSalary)

	fmt.Println("===== MULTIPLIER =====")
	multiplyByTwo := getMultiplier(2)
	fmt.Printf("Salary x 2 = $%.0f\n\n", multiplyByTwo(netSalary))

	fmt.Println("===== SALARY TRACKER (CLOSURE) =====")
	trackTotal := salaryTracker()
	fmt.Printf("Added $%.0f -> Running Total: $%.0f\n", netSalary, trackTotal(netSalary))
	fmt.Printf("Added $700 -> Running Total: $%.0f\n", trackTotal(700))
	fmt.Printf("Added $800 -> Running Total: $%.0f\n\n", trackTotal(800))

	fmt.Println("===== AVERAGE SALARY =====")
	salaries := []float64{netSalary, 700, 800}
	avgSalary := calculateAverage(salaries...)
	fmt.Printf("Average: $%.0f\n\n", avgSalary)

	fmt.Println("===== FACTORIAL =====")
	var num int
	fmt.Print("Enter Number: ")
	fmt.Scanln(&num)

	if num < 0 {
		fmt.Println("Negative numbers are not allowed")
		return
	}

	fmt.Printf("Factorial: %d\n", factorial(num))
}
