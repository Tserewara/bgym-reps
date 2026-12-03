# 04 · A column of names

A receipt prints the customer's name in a column 10 characters wide, between two `|`. A name longer than that keeps its first 7 characters and ends in `...`. `reps/04/main.go` has nothing in it yet but its package line. Write a program that prints the column for these four names, one per line, in this order:

```
Mia
Zoë Dupont
Dorothée Laurent
Bartholomew Smith
```

Characters here are what a person reading the receipt would count: `Zoë` has three. Every accented letter in these names is stored as a single character, so the standard library is all you need.

Run it with `go run ./reps/04`.

Expected:

```
|Mia       |
|Zoë Dupont|
|Dorothé...|
|Barthol...|
```

If Zoë Dupont got cut, a line comes out narrower than the others, or a `�` shows up, you counted something other than characters.
