# Lab 1: Where Does a Go Value Live?

[简体中文](001-escape-analysis.zh-CN.md) · [Go setup](../../setup.md)

A goroutine’s **stack** holds storage for its active function calls. An object on the **heap** can stay alive as long as reachable references to it exist, including after the call that created it returns. **Escape analysis** is the compiler’s analysis of where references can flow. It helps Go decide whether a value can safely live on the stack. [Go FAQ on stack and heap allocation](https://go.dev/doc/faq#stack_or_heap)

## Compare two uses of `&value`

Both benchmarks create a `uint64` and pass its address to `readValue`, which returns the number it reads. `//go:noinline` keeps that function call visible in the compiled code. In `BenchmarkLocalPointer`, the pointer is only used during the call. `BenchmarkEscapingPointer` also stores the address in a package-level variable, which can keep the value reachable after the iteration ends. [Benchmark source](001-escape-analysis_test.go)

## Read the compiler’s decision

Run the commands from this lab’s directory. The benchmark uses `testing.B.Loop`, available in Go 1.24 and later. [Go benchmark API](https://pkg.go.dev/testing#B.Loop)

```sh
go test -run '^$' -gcflags=-m=2 001-escape-analysis_test.go 2>&1 \
  | grep '001-escape-analysis_test.go:'
```

Look for these messages in the output. [Go compiler diagnostics for escape analysis](https://go.dev/doc/gc-guide#Escape_analysis)

- `p does not escape` refers to `readValue`. The function reads through the pointer and returns a number.
- `moved to heap: value` refers to the `value` in `BenchmarkEscapingPointer`. The preceding lines trace its address into `retainedPointer`.

## Measure heap allocations

```sh
go test -run '^$' -bench . -benchmem 001-escape-analysis_test.go
```

On Go 1.27.5 on `darwin/arm64`, the allocation columns were consistent across three runs.

| Benchmark | B/op | allocs/op |
| --- | ---: | ---: |
| `BenchmarkLocalPointer` | 0 | 0 |
| `BenchmarkEscapingPointer` | 8 | 1 |

`B/op` is heap bytes allocated per operation and `allocs/op` is the number of heap allocations per operation. The local case can pass a pointer to stack storage. The escaping case allocates one `uint64` per iteration and retains its address in the global. These counters measure heap allocation. The compiler’s diagnostics show which value caused it. [Go benchmark allocation metrics](https://pkg.go.dev/testing#BenchmarkResult.AllocsPerOp)
