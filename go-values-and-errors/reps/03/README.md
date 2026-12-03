# 03 · Three deploys, one config loader

`reps/03/main.go` loads a service's config from its environment. A setting that is missing falls back to its default; a setting that is present but invalid makes the service refuse to start. `main` tries it on three deploys. Read the file first, then run it: `go run ./reps/03`.

Fix `loadConfig` so it does what its comment says.

Expected, once it's right (your wording of the last line may differ, as long as it refuses and names `TIMEOUT` and its value):

```
port=9000 timeout=5s
refused: PORT "90a0": strconv.Atoi: parsing "90a0": invalid syntax
refused: TIMEOUT "5": time: missing unit in duration "5"
```

The file as shipped prints `port=9000 timeout=30s` on the third line.
