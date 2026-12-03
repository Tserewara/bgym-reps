package main

import (
	"errors"
	"fmt"
)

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
	{1007, "Chloe", "keyboard", 1, 4990},
}

// ErrNotFound means the order does not exist.
var ErrNotFound = errors.New("not found")

var errReplicaTimeout = errors.New("replica timeout")

// readRow is the storage driver. found is false when there is no such row.
// Leave it as it is: order 1007 sits on a replica that is timing out today.
func readRow(id int) (o Order, found bool, err error) {
	if id == 1007 {
		return Order{}, false, errReplicaTimeout
	}
	for _, row := range orders {
		if row.ID == id {
			return row, true, nil
		}
	}
	return Order{}, false, nil
}

// Write findOrder and statusFor below main. Leave main as it is.
func main() {
	for _, id := range []int{1001, 9999, 1007} {
		_, err := findOrder(id)
		fmt.Println(id, statusFor(err), err)
	}
}
