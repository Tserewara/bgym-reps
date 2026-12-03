# 05 · Ten percent off for Ana

`reps/05/main.go` gives Ana 10% off every order she placed, then prints the orders with their unit prices. Read it first, then run it: `go run ./reps/05`.

Fix `applyDiscount` so the discount reaches the orders.

Expected, once it's right:

```
1001 Ana   keyboard  44.91
1002 José  mouse     19.90
1003 Ana   cable     3.91
1004 Zoë   monitor   899.00
1008 Ana   mouse     17.91
```

The file as shipped prints Ana's prices unchanged: 49.90, 4.35 and 19.90.
