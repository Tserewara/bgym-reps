# Go · Values and Errors

Ten short Go programs about a small shop's orders. In six of them you write the code. The other four are already written, the way an assistant writes them: they compile, `go vet` has nothing to say about them, and each one is wrong in one place that you find by reading, then fix.

The set assumes you program in some other language and have never written Go. It doesn't explain the language. When a rep needs something you haven't met yet (a slice, a method, a wrapped error), looking it up is part of the rep.

What it trains is reading Go and knowing what it will do. Most of the reps turn on what gets copied and what gets shared, and the rest on what a string is made of and what an error still carries once it has been wrapped. Code that gets those wrong compiles and runs, so the output is the only place it shows.

It runs on Go 1.27 and nothing else: no database, no container. You work in a copy of the set's starter, a repository of your own, and installing Go and turning the copy into a Go module is its first task.

Each rep lives in `reps/NN/`: the statement in `README.md` and the code in `main.go`, plus a `cart.go` you write in rep 06. You run a rep from the root of your copy with `go run ./reps/NN`. Most reps carry their data in `main.go` itself. Rep 02 reads `seed/orders.csv`, an export that isn't clean, on purpose. Money is in integer cents everywhere.
