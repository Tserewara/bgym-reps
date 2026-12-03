# 01 · Orders per customer

`reps/01/main.go` holds a week of a small shop's orders. Print one line per customer: the name, how many orders they placed and what they spent, in reais with two decimals, separated by spaces.

An order with a quantity of 0 was cancelled. It doesn't count towards the number or the total, but the person who placed it is still a customer and gets a line. Customers come out in alphabetical order, and the output is the same every time you run it.

Run it from the root of your copy: `go run ./reps/01`.

Expected:

```
Ana 3 82.85
Bruno 0 0.00
Carla 1 49.90
José 2 119.70
Zoë 1 899.00
```

If Bruno is missing, the cancelled order decided who exists. Run it five times before you call it done: if the lines ever come out in another order, it isn't sorted yet.
