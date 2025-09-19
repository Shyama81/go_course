package main

import "fmt"

type payment struct {
	gateway stripe
}

func (p payment) makePayment(amount float32) {
	// razorpayPaymentGw := razorpay{}
	// razorpayPaymentGw.pay(amount)
	// stripepayPaymentGw := stripe{}
	// stripepayPaymentGw.pay(amount)
	p.gateway.pay(amount)
}

type razorpay struct{}

func (r razorpay) pay(amount float32) {
	fmt.Println("making payment using razorpay", amount)
}

type stripe struct{}

func (s stripe) pay(amount float32) {
	fmt.Println("making payment using stripepay", amount)
}

func main() {
	stripepayPaymentGw := stripe{}
	newPayment := payment{
		gateway: stripepayPaymentGw,
	}
	newPayment.makePayment(100)

}
