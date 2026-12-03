# 04 · A column of names

A receipt prints the customer's name in a column 10 characters wide, between two `|`. A name longer than that keeps its first 7 characters and ends in `...`. Write `reps/04/main.go` so it prints the column for the names in that file, one per line.

Characters here are what a person reading the receipt would count: `José` has four. Every accented letter in these names is stored as a single character, so the standard library is all you need.

Run it with `go run ./reps/04`.

Expected:

```
|Ana       |
|José Silva|
|Conceiç...|
|Barthol...|
```

If José Silva got cut, a line comes out narrower than the others, or a `�` shows up, you counted something other than characters.
