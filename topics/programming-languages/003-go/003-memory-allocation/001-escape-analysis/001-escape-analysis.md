# Lab 1: Where Does a Go Value Live?

[简体中文](001-escape-analysis.zh-CN.md) · [Go setup](../../setup.md)

A goroutine’s **stack** holds storage for its active function calls. A stack slot can be reused after a call returns or a loop moves on to the next iteration. An object on the **heap** can stay alive as long as it’s reachable through references, including after the call that created it returns. [Go FAQ on stack and heap allocation](https://go.dev/doc/faq#stack_or_heap)

## How escape analysis works

**Escape analysis** happens at compile time. The Go compiler follows pointers through assignments, function arguments, and return values. At a direct call, it can use a summary of what the called function does with each argument, such as returning it, storing it in longer-lived memory, or only reading through it. [Go compiler escape analysis](https://go.dev/src/cmd/compile/internal/escape/escape.go#L21)

The compiler asks whether a reference could still be used after its stack slot becomes reusable. A helper that only reads through a pointer can take the address of a value on the caller’s stack. A package-level variable can hold the same address past the current call or loop iteration, so storing the address there makes the pointed-to value escape to the heap. Storing the address in an object already on the heap also makes the value escape.

Returning `&x` from a helper passes the address to its caller. If the compiler inlines the helper, it can consider the caller’s use directly. When that use stays local, `x` can fit in the caller’s stack frame. The decision follows how long the reference can be used in the compiled code. [Go compiler optimization passes](https://go.dev/src/cmd/compile/README) · [Go FAQ on allocation lifetime](https://go.dev/doc/faq#stack_or_heap)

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
- `moved to heap: value` refers to the `value` in `BenchmarkEscapingPointer`. The preceding lines trace its address into `retainedPointer`. In this lab the message means the compiler arranges for `value` to be allocated on the heap from the start.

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
