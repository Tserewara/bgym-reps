# Go · Values and Errors

Ten short Go programs about a small shop's orders, for a first contact with the language. The set trains writing first and reading second. In six reps you write the code: two start from a file with nothing in it but its package line, rep 06 from a file that doesn't exist yet, and the other three from a program whose data and `main` are already there. The remaining four are already written, the way an assistant writes them: they compile, `go vet` has nothing to say about them, and each one is wrong in one place that you find by reading, then fix.

The set assumes you program in some other language and have never written Go. It doesn't explain the language. When a rep needs something you haven't met yet (a slice, a method, a wrapped error), looking it up is part of the rep.

Writing or reading, the reps turn on the same few things: what gets copied and what gets shared, what a string is made of, and what an error still carries once it has been wrapped. Code that gets those wrong compiles and runs, so the output is the only place it shows.

It runs on Go 1.27 and nothing else: no database, no container. You work in a copy of the set's starter, a repository of your own, and installing Go and turning the copy into a Go module is its first task.

Each rep lives in `reps/NN/`: the statement in `README.md` and the code in `main.go`, plus a `cart.go` you write in rep 06. You run a rep from the root of your copy with `go run ./reps/NN`. Where a rep needs data, it is in its `main.go` or in its statement. Rep 02 is the exception: it reads `seed/orders.csv`, an export that isn't clean, on purpose. Money is in integer cents everywhere.
