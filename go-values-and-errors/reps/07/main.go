package main

import "fmt"

// Order is one line of the shop's orders. Money is in cents.
type Order struct {
	ID        int
	Customer  string
	Item      string
	Qty       int
	UnitCents int
}

// Total is what the order costs, in cents.
func (o Order) Total() int { return o.Qty * o.UnitCents }

var orders = []Order{
	{1001, "Alice", "keyboard", 1, 4990},
	{1002, "Omar", "mouse", 2, 1990},
	{1003, "Alice", "cable", 3, 435},
	{1004, "Zoë", "monitor", 1, 89900},
	{1005, "Ben", "mouse", 0, 1990},
	{1006, "Omar", "headset", 1, 7990},
	{1007, "Chloe", "keyboard", 1, 4990},
	{1008, "Alice", "mouse", 1, 1990},
}

// Write topOrders below main. Leave main as it is.
func main() {
	for _, o := range topOrders(orders, 3) {
		fmt.Printf("%d %d.%02d\n", o.ID, o.Total()/100, o.Total()%100)
	}
	fmt.Print("all orders:")
	for _, o := range orders {
		fmt.Print(" ", o.ID)
	}
	fmt.Println()
}
