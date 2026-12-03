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

// ValidationError says which field of an order is wrong, and how.
type ValidationError struct {
	Field   string
	Problem string
}

func (e *ValidationError) Error() string {
	return e.Field + " " + e.Problem
}

// validate checks an order before it is saved.
func validate(o Order) error {
	var verr *ValidationError
	switch {
	case o.Qty < 0:
		verr = &ValidationError{"qty", "is negative"}
	case o.UnitCents <= 0:
		verr = &ValidationError{"unit price", "must be positive"}
	}
	return verr
}

var incoming = []Order{
	{1011, "Alice", "keyboard", 1, 4990},
	{1012, "Ben", "mouse", 1, 0},
	{1013, "Chloe", "cable", 2, 435},
	{1014, "David", "webcam", 1, 12900},
}

func main() {
	saved, rejected := 0, 0
	for _, o := range incoming {
		if err := validate(o); err != nil {
			fmt.Printf("%d rejected: %v\n", o.ID, err)
			rejected++
			continue
		}
		saved++
	}
	fmt.Printf("saved %d, rejected %d\n", saved, rejected)
}
