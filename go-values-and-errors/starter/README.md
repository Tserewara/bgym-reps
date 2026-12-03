# Go · Values and Errors

Your copy of the set. Every rep is a small program in `reps/NN/`: you write six of them and fix the other four. Commit your code here as you go, so doing a rep again weeks later can be compared with the first go.

The statements are on the bench (backendgym.com/reps/go-values-and-errors) and in `reps/NN/README.md`.

## First task: Go, and a module

Every rep runs with `go run`, so you need Go 1.27. Installing it is part of the set: the official download, your system's package manager or a version manager will all do.

Then this copy has to become a Go module, because `go run ./reps/03` refuses to run outside one. One command at the root of your copy writes the file that makes it a module. The module's name can be anything.

<details>
<summary>Stuck? A hint for the module</summary>

The file is `go.mod`. `go help mod` lists the command that writes it. Run it at the root of your copy, not inside `reps/`.
</details>

<details>
<summary>Still stuck?</summary>

`go mod init` takes the module's name as its argument. A short name like `reps` is fine for a module nobody imports.
</details>

### Check it

- `go version` names `go1.27` (followed by the patch number and your platform).
- `go run ./reps/03` runs, and the first line it prints is `port=9000 timeout=5s`.

Reps 02, 04, 06, 07 and 09 don't compile until you've written them (02 and 04 start with nothing but their package line), and neither does `go build ./...`. Run one rep at a time.

## Doing a rep

1. Read the statement, `reps/NN/README.md`. When the rep ships code, read the code before you run it.
2. Write or fix the code in `reps/NN/`.
3. Run it from the root of your copy: `go run ./reps/NN`.
4. Compare with the expected output in the statement, and work out why the wrong version did what it did.
5. On the rep's page on the bench (signed in with GitHub), answer the questions under "After the rep" in the Conclusions box, then mark it done with a line on what it showed you.

## Starting over

To put a rep back the way it was shipped, restore it from your copy's first commit: `git restore --source=$(git rev-list --max-parents=0 HEAD) reps/NN`. The `cart.go` in rep 06 isn't in that commit, so delete it as well.
