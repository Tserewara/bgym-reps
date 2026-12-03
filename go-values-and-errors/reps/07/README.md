# 07 · The three biggest orders

Write `topOrders(orders []Order, n int) []Order` in `reps/07/main.go`. It returns the n orders with the largest total, largest first; when two totals are equal, the lower ID comes first. `main` prints them, then prints every order's ID in the order the caller's slice holds them afterwards. Leave `main` as it is.

The caller's slice is the shop's record. Asking for the top three leaves it exactly as it was.

Run it with `go run ./reps/07`.

Expected:

```
1004 899.00
1006 79.90
1001 49.90
all orders: 1001 1002 1003 1004 1005 1006 1007 1008
```

If 1007 shows up instead of 1001, the tie went the wrong way. If the last line doesn't start with 1001, your function rearranged the shop's record.
