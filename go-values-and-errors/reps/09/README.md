# 09 · Not found, or broken

An HTTP handler has to tell a missing order (404) from a storage failure (500). Write two functions in `reps/09/main.go`:

- `findOrder(id int) (Order, error)` looks the order up with `readRow`. Every error it returns starts with the order it was about: `order 9999: ...`.
- `statusFor(err error) int` turns what `findOrder` returned into a status: 200, 404 or 500.

Leave `readRow` and `main` as they are. Run it with `go run ./reps/09`.

Expected:

```
1001 200 <nil>
9999 404 order 9999: not found
1007 500 order 1007: replica timeout
```

If 9999 comes out as 500, the not-found didn't survive the trip from `findOrder` to `statusFor`.
