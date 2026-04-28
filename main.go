package main

import "fmt"


type Payment struct {
	Amount float64
}


type PaymentProcessor interface {
	Pay(p Payment) error
}



type CardProvider struct{}
func (c CardProvider) Pay(p Payment) error {
	fmt.Printf("Списано %.2f через банковскую карту\n", p.Amount)
	return nil
}

type CryptoProvider struct{}
func (cr CryptoProvider) Pay(p Payment) error {
	fmt.Printf("Списано %.2f в BTC\n", p.Amount)
	return nil
}


type Shop struct {
	processor PaymentProcessor // Магазину всё равно, какой сервис внутри
}

func (s *Shop) Checkout(amount float64) {
	p := Payment{Amount: amount}
	err := s.processor.Pay(p)
	if err != nil {
		fmt.Println("Ошибка оплаты:", err)
	}
}


func main() {
	card := CardProvider{}
	shopWithCard := Shop{processor: card}
	shopWithCard.Checkout(100.50)

	crypto := CryptoProvider{}
	shopWithCrypto := Shop{processor: crypto}
	shopWithCrypto.Checkout(500.00)
}