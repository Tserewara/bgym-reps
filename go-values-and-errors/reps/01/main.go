package main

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
	{1005, "Ben", "mouse", 0, 1990},
	{1006, "Omar", "headset", 1, 7990},
	{1007, "Chloe", "keyboard", 1, 4990},
	{1008, "Alice", "mouse", 1, 1990},
}

func main() {
}
