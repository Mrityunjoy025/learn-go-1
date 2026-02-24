package main

import "fmt"

type OrderStatus string

const (
	Recieved  OrderStatus = "received"
	Confirmed             = "confirmed"
	Prepared              = "prepared"
	Delivered             = "delivered"
)

func changeOrderStatus(status OrderStatus) {
	fmt.Println("changing order status to", status)
}

// enumerated types
func main() {
	changeOrderStatus(Delivered)
}
