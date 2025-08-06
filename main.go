package main

import (
	"fmt"
	"github.com/billdev1958/paymentAx01/payment"
	"log"
)

type PaymentProcessor interface {
	ProcessPayment(ammount float32) error
}

type Account interface {
	Available() float32
}

type PaymentMethods interface {
	PaymentProcessor
	Account
}

func main() {
	var cc PaymentMethods = payment.NewCreditCard("Billy Rivera Salinas", "371449635398431", 12, 2026, 5000)

	err := cc.ProcessPayment(500)
	if err != nil {
		log.Printf("error processing payment: %v\n", err)
	} else {
		log.Printf("Processed payment. Remaining credit: %v\n", cc.Available())
	}

	cc = payment.NewBankAccount("Billy Rivera Salinas", "4360000001000005", 4000)
	err = cc.ProcessPayment(1000)
	if err != nil {
		log.Printf("error processing payment: %v\n", err)
	} else {
		log.Printf("Processed payment. Remaining credit: %v\n", cc.Available())
	}

	fmt.Println("Hello world")
}
