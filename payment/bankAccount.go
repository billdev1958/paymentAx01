package payment

import "errors"

type BankAccount struct {
	ownerName     string
	accountNumber string
	balance       float32
}

func NewBankAccount(ownerName, accountNumber string, balance float32) *BankAccount {
	return &BankAccount{
		ownerName:     ownerName,
		accountNumber: accountNumber,
		balance:       balance,
	}
}

func (bc BankAccount) Available() float32 {
	return bc.balance
}

func (bc *BankAccount) ProcessPayment(ammount float32) error {
	if bc.balance < ammount {
		return errors.New("insufficient funds for transaction")
	}

	bc.balance = bc.balance - ammount

	return nil
}
