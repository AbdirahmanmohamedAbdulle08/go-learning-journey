package main

import (
	"fmt"
)

func validateEmployeeAge(name string, age int, errorChannel chan error) {
	if age < 18 {
		errorChannel <- fmt.Errorf("Waa la diiday: %s (Da'diisu waa %d, waxay ka yar tahay 18)", name, age)
	} else {
		fmt.Printf("Waa la aqbalay: %s (Da'diisu waa %d)\n", name, age)
		errorChannel <- nil
	}
}

func main() {
	errorChannel := make(chan error)

	go validateEmployeeAge("Ahmed", 25, errorChannel)
	go validateEmployeeAge("Hassan", 16, errorChannel)
	go validateEmployeeAge("Ali", 19, errorChannel)

	for i := 0; i < 3; i++ {
		err := <-errorChannel
		if err != nil {
			fmt.Println(err)
		}
	}
}
