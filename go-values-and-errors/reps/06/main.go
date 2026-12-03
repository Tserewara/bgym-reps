package main

import "fmt"

// Write the Cart type and its methods in cart.go, in this directory.
// Leave main as it is.
func main() {
	var c Cart
	c.Add("keyboard", 4990)
	c.Add("mouse", 1990)
	c.Add("mouse", 1990)
	c.Add("cable", 435)
	c.Remove("mouse")

	total := c.Total()
	fmt.Printf("%d items, %d.%02d\n", c.Count(), total/100, total%100)
	fmt.Println(c.Items())
}
