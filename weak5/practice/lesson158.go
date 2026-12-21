package main

import (
	"fmt"
	"time"
)

func sendEmail(ch chan string) {
	time.Sleep(300 * time.Millisecond)
	ch <- "Email: Fariintaada cusub waa la diray!"
}

func sendSMS(ch chan string) {
	time.Sleep(150 * time.Millisecond)
	ch <- "SMS: Lambarkaaga xaqiijinta waa 4829."
}

func main() {
	emailChannel := make(chan string)
	smsChannel := make(chan string)

	go sendEmail(emailChannel)
	go sendSMS(smsChannel)

	for i := 0; i < 2; i++ {
		select {
		case emailMsg := <-emailChannel:
			fmt.Println("Laga helay Email ->", emailMsg)
		case smsMsg := <-smsChannel:
			fmt.Println("Laga helay SMS   ->", smsMsg)
		}
	}
}
