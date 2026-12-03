# 02 · Load the orders file

`seed/orders.csv` is the same shop's export from its old system: a header, then one order per line, with the unit price in dollars. `reps/02/main.go` has nothing in it yet but its package line. Write a type for an order (its ID, customer, item, quantity and unit price in integer cents) and a program that reads the file into a slice of them, then prints how many orders it loaded and their total (quantity times unit price, summed).

A unit price has a dot before the cents, and the cents may be left out: `5` is five dollars. A line whose price doesn't follow that, or that is missing a field, can't be read. Each of those gets one line on standard error that names its line number in the file, counting the header as line 1, and the program carries on with the rest. A cancelled order, with a quantity of 0, still loads.

A price becomes cents exactly: `19.90` is 1990, every time.

Run it from the root of your copy, so the path to `seed/` resolves: `go run ./reps/02`.

Expected, on standard output:

```
loaded 8 orders, total 1106.55
```

and two lines on standard error, one for line 8 and one for line 10. If the total is a few cents short, print each order's cents next to the price in the file and compare. If the errors name lines 7 and 9, the header didn't count as a line.
