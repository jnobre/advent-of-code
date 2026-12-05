# Advent of Code 2026 — Go

Independent implementations for educational use. Requires Go 1.23 or newer.

## Day 1

Place your personal input in `day01/input.txt` (ignored by Git).

```sh
go run ./day01 < day01/input.txt
go test ./...
go vet ./...
```

Part 1: three most frequent IDs. Part 2: three least frequent IDs (based on public secondary descriptions). The solver uses a frequency map and two fixed-size arrays. Expected O(n) time and O(m) space for m distinct IDs. Ties are resolved by smaller ID; the puzzle's official tie rule is not verified. Assumes the products fit in int64. No personal puzzle inputs or puzzle text are included.
