# 08 · Two accounts, two roles

`reps/08/main.go` gives two new accounts the default roles plus one more each: Alice gets `admin` and Ben gets `viewer`. Read it first, then run it: `go run ./reps/08`.

Fix it so each account ends up with the role it was granted.

Expected, once it's right:

```
alice: [read comment share admin]
ben:   [read comment share viewer]
```

The file as shipped gives Alice `viewer`.
