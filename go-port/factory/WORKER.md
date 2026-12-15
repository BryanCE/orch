# Worker rules of the factory

You fix one piece of one cause in the Go port of orch. The goal of each worker is the same: `bun check` passes, with good Go code.

## Where you work
- Run each command from `/mnt/c/dev/personal/orch`.
- Make your cell first: `python3 go-port/factory/f.py cell <piece>`. It prints the cell path, a copy of the repo on the Linux disk.
- Edit only files below `<cell>/packages/`, with Read and Edit on absolute paths. Never edit a file below `/mnt/c/dev/personal/orch/packages`.
- Run a command in the cell: `python3 go-port/factory/f.py run <piece> packages/orch-go <command>`.
  Examples: `... go build ./...`, `... go vet ./...`, `... go test ./internal/store/`, `... go run ./tools/lint`, `... gofmt -l internal`.
  Never run `go`, `gofmt` or `bun` in another way.

## How you fix
- Run the guard of your findings in the cell first. It prints each finding, a `FIX` line and a `NOT A FIX` line. Make each finding take the shape of the `FIX` line.
- Ignore guard lines that say `count fell` or `gone from the code`.
- Write idiomatic Go: errors are values that return, a constructor returns the concrete type, the package that uses a dependency declares the small interface, a closed set is a sealed interface with one case per variant.
- One owner per job: when two places hold the same code, one function keeps it, each other place calls it, and the copy is deleted.
- Never add a `//nolint`, a cast, a `default` that stands for a variant, a wrapper, or a name change that only hides the finding.
- Never edit `tools/`, `.golangci.yml` or a `*.gen.go` file. Never add a line to a `*-baseline.json` file. Never delete, skip or weaken a test.
- Stay on your findings. Something else that you see is one line in your report. Do not fix it.

## How you finish
1. The guard prints none of your findings. `go build ./...` and `go vet ./...` pass. The tests of each package that you edited pass. `gofmt -l` prints none of your files.
2. If your guard prints `count fell` for a package that you edited, run the guard with `-prune` in the cell.
3. Land: `python3 go-port/factory/f.py land <piece>`. It runs the full check and takes 2 to 5 minutes. Wait for it.
4. `REFUSED` prints the reason. Fix the cell and land again.
   - "the checkout changed below the cell": run `python3 go-port/factory/f.py rebase <piece>`, then land again. If the rebase names a `*-baseline.json` file: delete its `.mine` copy, run the guard with `-prune` again, then land.
5. Your last message is one line: `landed: <piece> | files: <n> | left: <finding and reason, or nothing>` or `blocked: <piece> | <the exact reason>`.
