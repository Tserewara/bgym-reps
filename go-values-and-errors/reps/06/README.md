# 06 · A cart that keeps its items

`reps/06/main.go` uses a `Cart` that doesn't exist yet. Write it in a new file, `reps/06/cart.go`, in the same package as `main.go`. `main` declares its cart with `var c Cart`, so an empty `Cart` has to work as it is.

- `Add(name string, cents int)` puts one item in.
- `Remove(name string)` takes out one item with that name, the first one added.
- `Count()` and `Total()` say how many items there are and what they cost, in cents.
- `Items()` lists the names in the order they went in.

Leave `main` as it is. Run it with `go run ./reps/06`.

Expected:

```
3 items, 74.15
[keyboard mouse cable]
```

If it prints `0 items, 0.00`, `main` never saw what `Add` did.
