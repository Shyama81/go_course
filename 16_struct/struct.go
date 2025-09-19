package main

import (
	"fmt"
	"time"
)

type customer struct {
	name  string
	phone int
}
type order struct {
	id        string
	amount    float32
	status    string
	createdAt time.Time
	customer
}

// func newOrder(id string, amount float32, status string) *order {
// 	myOrder := order{
// 		id:     id,
// 		amount: amount,
// 		status: status,
// 	}
// 	return &myOrder
// }

// receiver type

// func (o *order) changeStatus(status string) {
// 	o.status = status

// }

func main() {
	myCustomer := customer{
		name:  "john",
		phone: 1234,
	}
	myOrder := order{
		id:        "1",
		amount:    50.00,
		status:    "received",
		createdAt: time.Now(),
		customer:  myCustomer,
	}
	fmt.Println(myOrder.customer)
	// myOrder := newOrder("1", 50.00, "received")
	// fmt.Println(myOrder)
	// myOrder := order{
	// 	id:     "1",
	// 	amount: 50.00,
	// 	status: "received",
	// }
	// myOrder.createdAt = time.Now()
	// myOrder.changeStatus("confirmed")

	// fmt.Println(myOrder)

}
