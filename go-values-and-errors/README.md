# Go · Values and Errors

Ten short Go programs about a small shop's orders. In six of them you write the code. The other four are already written, the way an assistant writes them: they compile, `go vet` has nothing to say, and they do the wrong thing in one place. You read them, run them and fix them.

The set assumes you program in some other language and have never written Go. It doesn't explain the language. When a rep needs something you haven't met yet, a slice, a method, a wrapped error, looking it up is part of the rep.

What it trains is knowing what a piece of Go does when you read it: which values get copied and which get shared, what a string is made of, and what an error still carries after it has been wrapped. Those are the places where Go that looks right runs fine and returns the wrong thing.

It runs on Go 1.27 and nothing else: no database, no container. You work in a copy of the set's starter, a repository of your own, and installing Go and turning the copy into a Go module is its first task.

Each rep lives in `reps/NN/`: the statement in `README.md` and the code in `main.go`, plus a `cart.go` you write in rep 06. You run a rep from the root of your copy with `go run ./reps/NN`. Most reps carry their data at the top of `main.go`. Rep 02 reads `seed/orders.csv`, where two lines won't parse, on purpose. Money is in integer cents everywhere.
