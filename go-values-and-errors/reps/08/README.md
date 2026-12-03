# 08 · Two accounts, two roles

`reps/08/main.go` gives two new accounts the default roles plus one more each: Ana gets `admin` and Bruno gets `viewer`. Read it first, then run it: `go run ./reps/08`.

Fix it so each account ends up with the role it was granted.

Expected, once it's right:

```
ana:   [read comment share admin]
bruno: [read comment share viewer]
```

The file as shipped gives Ana `viewer`.
