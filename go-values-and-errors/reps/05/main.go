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

var orders = []Order{
	{1001, "Alice", "keyboard", 1, 4990},
	{1002, "Omar", "mouse", 2, 1990},
	{1003, "Alice", "cable", 3, 435},
	{1004, "Zoë", "monitor", 1, 89900},
	{1008, "Alice", "mouse", 1, 1990},
}

// applyDiscount takes pct percent off the unit price of every order placed
// by customer. Cents are rounded down.
func applyDiscount(orders []Order, customer string, pct int) {
	for _, o := range orders {
		if o.Customer == customer {
			o.UnitCents = o.UnitCents * (100 - pct) / 100
		}
	}
}

func main() {
	applyDiscount(orders, "Alice", 10)
	for _, o := range orders {
		fmt.Printf("%d %-5s %-9s %d.%02d\n", o.ID, o.Customer, o.Item, o.UnitCents/100, o.UnitCents%100)
	}
}
