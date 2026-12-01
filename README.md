# Advent of Code 2026

Go 1.27. Each day is copied from `template/`. Change those files when you want later days to start from something new. Days already created stay as they are.

Shared packages (`readfile`, `utils`, `colors`) live at the repo root and are imported. Add a file under `template/` when a new day should start with its own copy.

## Setup

Go is pinned in `.tool-versions` and `go.mod`.

```sh
asdf plugin add golang https://github.com/asdf-community/asdf-golang.git
asdf install
```

## New day

```sh
./scripts/new-day
./scripts/new-day 3
```

The first form uses the next `day-NN` directory. The second creates that day. Puzzle input pasted into `day-NN/inputs/input.txt` is gitignored. `inputs/test.txt` is the sample and is committed.

## Run a part

```sh
cd day-01/part1
go test
go run .
go run . ../inputs/input.txt
```

`go test ./...` from the repo root runs every package, including the template.

Go has no built-in watch mode. `gow` reruns a `go` command when `.go` files in the current directory change.

```sh
go install github.com/mitranim/gow@latest
asdf reshim golang
```

`asdf reshim` is required so the new binary is on your path. From a part directory:

```sh
gow test
gow -c test
gow run .
```

`-c` clears the terminal before each run. `gow test ./...` from the repo root reruns every package.

Launch Package debugs the package of the file you have open. The tasks `go test (package)` and `go run (package)` do the same from that directory.
