package main

import (
	"fmt"
	"time"
)

type customer struct {
	name  string
	phone string
}

type order struct {
	id        string
	amount    float32
	status    string
	createdAt time.Time // nanosecond precision
	customer
}

// func newOrder(id string, amount float32, status string) *order {
// 	//initial setup goes here...
// 	myOrder := order{
// 		id:     id,
// 		amount: amount,
// 		status: status,
// 	}
// 	return &myOrder
// }

// // reciever type
// func (o *order) changeStatus(status string) {
// 	o.status = status
// }

// func (o order) getAmount() float32 {
// 	return o.amount
// }

func main() {

	newCustomer := customer{
		name:  "john",
		phone: "1234567890",
	}

	newOrder := order{
		id:       "1",
		amount:   30,
		status:   "received",
		customer: newCustomer,
	}

	fmt.Println(newOrder)

	// language := struct {
	// 	name   string
	// 	isGood bool
	// }{"golang", true}

	// fmt.Println(language)

	// myOrder := newOrder("1", 30.50, "recieved")
	// fmt.Println(myOrder.amount)
	// fmt.Println(*myOrder)
	// // if you don't set any field, default value is zero value.
	// int => 0, float =. 0, string "", bool =. false
	// myOrder := order{
	// 	id:     "1",
	// 	amount: 50.00,
	// 	status: "recieved",
	// }
	// myOrder.changeStatus("confirmed")

	// // myOrder2 := order{
	// // 	id:        "2",
	// // 	amount:    100.00,
	// // 	status:    "delivered",
	// // 	createdAt: time.Now(),
	// // }

	// // myOrder.createdAt = time.Now()
	// fmt.Println("Order struct", myOrder)
	// fmt.Println(myOrder.getAmount())
	// fmt.Println("Order struct", myOrder2)

}
