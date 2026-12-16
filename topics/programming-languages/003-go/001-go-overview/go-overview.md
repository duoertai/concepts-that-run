# Go’s Design and Runtime Tradeoffs

[简体中文](go-overview.zh-CN.md) · [Go setup](../setup.md)

Go combines static typing and native compilation with a runtime that schedules
goroutines and manages heap memory. We can examine those choices using the six
dimensions from the [language comparison](../../001-language-comparison/comparing-programming-languages.md).

## Language design

Go is statically typed. A type satisfies an interface through its method set,
so a consumer can define a small interface and use existing types that satisfy
it. Type parameters let a single implementation work with multiple types under
checked constraints. APIs commonly return recoverable errors as values, leaving
callers to choose how to handle or propagate them.
[Go specification](https://go.dev/ref/spec)

## Execution model

For a native target, the standard Go toolchain compiles code ahead of time for
a target operating system and CPU architecture. The executable includes the
Go runtime. Once the OS starts the process, its kernel schedules threads and
the Go runtime schedules goroutines on those threads.
[Go compiler](https://pkg.go.dev/cmd/compile) · [Operating-system overview](../../002-operating-system-overview/operating-system-overview.md)

## Resource management

The compiler uses escape analysis to decide which allocations can stay on the
stack. The garbage collector reclaims unreachable heap objects. Allocation rate
and the size of the live heap influence how much CPU time and memory the
collector uses. Programs still own the lifetimes of resources such as files
and sockets, which they close explicitly or through deferred cleanup.
[Go garbage collector guide](https://go.dev/doc/gc-guide)

## Concurrency

Goroutines let the runtime schedule many independent tasks across OS threads.
Channels coordinate tasks through communication. Shared state can also be
protected with synchronization such as a mutex. When a goroutine waits on a
channel, the runtime can park it and schedule other work.

The scheduler uses **G** for a goroutine, **M** for an OS thread, and **P** for
the runtime resources an M needs to run Go code. `GOMAXPROCS` sets the number
of Ps and therefore bounds simultaneous execution of Go code. The process can
have additional OS threads, including threads blocked in system calls.
[Go runtime scheduler notes](https://go.dev/src/runtime/HACKING#hdr-Scheduler_structures)

## Engineering characteristics

Go’s tools let you ask different questions of the same program. A CPU profile
shows where execution samples accumulate. An execution trace shows when
goroutines ran or waited. The race detector can find data races in code paths
exercised during a run. These observations depend on the workload and
environment.
[Go diagnostics](https://go.dev/doc/diagnostics) · [Race detector](https://go.dev/doc/articles/race_detector)

## Ecosystem and deployment

The standard toolchain covers dependency management, formatting, building,
and testing. The standard library includes facilities for networking,
cryptography, and HTTP. With cgo, Go code can call C libraries, which can add
a native compiler or library requirements to a particular build or deployment.
[Go modules reference](https://go.dev/ref/mod) · [Standard library](https://pkg.go.dev/std) · [cgo documentation](https://pkg.go.dev/cmd/cgo)
