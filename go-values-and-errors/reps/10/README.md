# 10 · Saved or rejected

`reps/10/main.go` validates four incoming orders before they are saved. One of them has a unit price of 0 and should be rejected; the other three should be saved. Read it first, then run it: `go run ./reps/10`.

Fix `validate`.

Expected, once it's right:

```
1012 rejected: unit price must be positive
saved 3, rejected 1
```

The file as shipped rejects all four, and three of the reasons print as `<nil>`.
