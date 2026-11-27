# Go Learning Playground

A personal Go learning repository tracking exercises, experiments, and notes while working through **A Tour of Go**, **Go by Example**, and standalone CLI practice programs.

**Repository:** [github.com/DDreamer01/go](https://github.com/DDreamer01/go)

## Repository Structure

```text
.
├── tourofgo/           # Exercises from A Tour of Go
│   ├── 01-packages/
│   ├── 02-imports/
│   ├── 03-exported-names/
│   ├── 04-functions/
│   ├── 06-multiple-results/
│   ├── 07-named-results/
│   ├── 08-variables/
│   ├── 11-basic-types/
│   └── 15-constants/
├── gobyexample/        # Examples from Go by Example
│   ├── hello-world.go
│   ├── values.go
│   ├── variables.go
│   ├── constants.go
│   └── my-name.go
├── learning-go/        # Standalone Go modules with Makefile automation
│   ├── Makefile
│   └── cmd/
│       ├── hello/
│       ├── variables/
│       ├── complex/
│       └── quote/
├── hello.go            # Root playground & unit test
├── hello_test.go
├── time.go
└── go.mod
```

## Prerequisites

- [Go](https://go.dev/dl/) 1.26+ (built with Go 1.27.3 on Linux)
- `make` (optional, for `learning-go/`)

## Running Examples

### Clone the Repository

```bash
git clone https://github.com/DDreamer01/go.git
cd go
```

### A Tour of Go (`tourofgo/`)

Run any individual lesson file directly:

```bash
go run ./tourofgo/01-packages/packages.go
go run ./tourofgo/04-functions/functions.go
go run ./tourofgo/15-constants/numeric-constants.go
```

### Go by Example (`gobyexample/`)

```bash
go run ./gobyexample/hello-world.go
go run ./gobyexample/values.go
```

### Standalone Programs (`learning-go/`)

The `learning-go/` directory includes a `Makefile` for formatting, vetting, building, and running each sub-module under `cmd/`:

```bash
cd learning-go

# Format, vet, and build all programs (hello, variables, complex, quote)
make build

# Run a specific program
make run-hello
make run-variables
make run-complex
make run-quote

# Clean build artifacts
make clean
```

### Running Tests

```bash
go test -v .
```

## Resources

- [A Tour of Go](https://go.dev/tour/)
- [Go by Example](https://gobyexample.com/)
- [Effective Go](https://go.dev/doc/effective_go)
