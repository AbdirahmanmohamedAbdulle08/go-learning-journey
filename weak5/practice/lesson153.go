package main

import (
	"fmt"
	"time"
)

func printTask(name string) {
	for i := 1; i <= 5; i++ {
		fmt.Printf("%s - wareegga %d\n", name, i)
		time.Sleep(100 * time.Millisecond)
	}
}

func main() {
	go printTask("Task A")
	go printTask("Task B")
	go printTask("Task C")

	time.Sleep(1 * time.Second)
	fmt.Println("Dhammaan tasks-kii way dhammaadeen.")
}
