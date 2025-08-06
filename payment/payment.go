package payment

import "errors"

type CreditCard struct {
	cardHolder      string
	numberCard      string
	monthExpiration int
	yearExpiration  int
	creditAvailable float32
}

func NewCreditCard(cardHolder, numberCard string, monthExpiration, yearExpiration int, creditAvailable float32) *CreditCard {
	return &CreditCard{
		cardHolder:      cardHolder,
		numberCard:      numberCard,
		monthExpiration: monthExpiration,
		yearExpiration:  yearExpiration,
		creditAvailable: creditAvailable,
	}
}

func (cc CreditCard) Available() float32 {
	return cc.creditAvailable
}

func (cc *CreditCard) ProcessPayment(ammount float32) error {
	if cc.creditAvailable < ammount {
		return errors.New("insufficient funds for transaction")
	}

	cc.creditAvailable = cc.creditAvailable - ammount

	return nil
}
