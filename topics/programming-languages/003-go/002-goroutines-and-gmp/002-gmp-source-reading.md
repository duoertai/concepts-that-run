# Reading Go's G–M–P Scheduler in Runtime Source

[简体中文](002-gmp-source-reading.zh-CN.md) · [Goroutines and G–M–P](001-goroutines-and-gmp.md) · [Go overview](../001-go-overview/go-overview.md)

The previous article built the scheduling model. This article maps that model
to the runtime source. The goal is to follow one goroutine through creation,
scheduling, waiting, and wake-up without treating `runtime` as a collection of
unrelated implementation details.

Runtime internals change between Go releases. The discussion follows the Go
1.27.5 toolchain used by this series. When reading another release, start from
the corresponding version of the source and expect names or heuristics to
move.

## Start with the runtime's vocabulary

Begin with [`runtime/HACKING.md`](https://go.dev/src/runtime/HACKING#hdr-Scheduler_structures).
It is the runtime's own explanation of the scheduler:

- **G** is the goroutine and its execution state.
- **M** is an operating system thread. It may run Go code, runtime code, a
  system call, or be idle.
- **P** is the set of resources required to execute user Go code, including
  scheduler and allocation state. There are exactly `GOMAXPROCS` Ps.

The scheduler's central job is to match a G with an M while that M holds a P.
This explains why P is not simply another name for a CPU core. It is a runtime
resource that can move between Ms, and its per-P state reduces contention.

```mermaid
flowchart LR
    G["G<br/>work and user stack"] --> S["scheduler match"]
    M["M<br/>OS thread"] --> S
    P["P<br/>execution resources"] --> S
    S --> R["M executes G<br/>while holding P"]
```

The same document introduces `g0`, the system goroutine associated with each M,
and `gsignal`. `getg()` does not always mean the current user goroutine. When
runtime code is running on the system or signal stack, it may refer to `g0` or
`gsignal`; `getg().m.curg` is the usual way to reach the current user G.

## Inspect the data structures

Next read the definitions in [`runtime/runtime2.go`](https://go.dev/src/runtime/runtime2.go).
Do not try to memorize every field. Start with the fields that explain the
state transitions:

| Object | Fields worth following | Why they matter |
| --- | --- | --- |
| `g` | `sched`, atomic status, `m`, stack bounds | A G can save its registers and stack position, then resume later. |
| `m` | `curg`, `g0`, `p`, syscall state | An M can switch between a user G, runtime work, and a syscall. |
| `p` | local run queue, `runnext`, allocator state | P owns the local scheduling and allocation resources. |
| `schedt` | global run queue, idle M/P lists, counters | Global state connects otherwise local scheduler decisions. |

The declarations make the ownership relationships concrete. This is a shortened
excerpt from [`runtime2.go`](https://go.dev/src/runtime/runtime2.go#L471):

```go
type g struct {
    m      *m
    sched  gobuf
    atomicstatus atomic.Uint32
}

type m struct {
    g0   *g
    curg *g
    p    puintptr
}

type p struct {
    m       muintptr
    runq    [256]guintptr
    runnext guintptr
}
```

The excerpt is intentionally incomplete. `g.sched` is the saved execution
state, `m.curg` is the G currently running on an M, and `p.runq` is the local
queue that makes the P useful to the scheduler.

The source also reveals an important lifetime detail. `g`, `m`, and `p`
objects are heap allocated and kept type-stable rather than being freed like
ordinary short-lived objects. A completed G's object can instead be returned
to a free list and reused.

## Follow goroutine creation

Start at the language-level `go` statement and follow the runtime path into
[`newproc1`](https://go.dev/src/runtime/proc.go). The useful sequence is:

1. The runtime obtains a reusable G from the current P's free list when
   possible.
2. Otherwise it creates a G with a small initial user stack.
3. It initializes the saved stack and program-counter state so the G can start
   at its target function and eventually return through the runtime's exit
   path.
4. The caller places the new G on a local or global run queue.

The implementation is centered on [`newproc1`](https://go.dev/src/runtime/proc.go#L5352).
For orientation, its role can be summarized as:

```text
new G := newproc1(...)
enqueue(new G)
```

This is conceptual shorthand, not a verbatim source excerpt.

The important boundary is that creating a G does not immediately execute it.
Creation makes the G runnable. An M holding a P must later select it.

## Follow one scheduling round

The main path is [`schedule`](https://go.dev/src/runtime/proc.go),
[`findRunnable`](https://go.dev/src/runtime/proc.go), and
[`execute`](https://go.dev/src/runtime/proc.go):

```mermaid
flowchart LR
    N["new G"] --> Q["local or global run queue"]
    Q --> F["findRunnable"]
    F --> E["execute"]
    E --> R["G is running on M + P"]
    F -.-> W["work stealing"]
    F -.-> NP["netpoll and timers"]
```

`schedule` runs on the M's system stack and asks `findRunnable` for work.
`findRunnable` combines several policies rather than following one fixed
queue order. Its branches consider local work, global work, timers, network
polling, special runtime work, and stealing from another P. The source is more
useful when read as a set of invariants and fallbacks than as a short queue
algorithm.

The handoff from selection to execution is visible in two small excerpts from
[`proc.go`](https://go.dev/src/runtime/proc.go#L3346):

```go
gp, inheritTime, tryWakeP := findRunnable()
```

```go
mp.curg = gp
gp.m = mp
casgstatus(gp, _Grunnable, _Grunning)
```

The first asks for work. The second publishes which M owns the G and changes
the G from runnable to running before jumping to its saved state.

`execute` establishes the selected G as the M's current user goroutine and
transfers control to its saved state. When the G yields, blocks, is preempted,
or exits, control returns to the scheduler on the system stack.

## Follow parking and wake-up

For channel and synchronization waits, follow [`gopark`](https://go.dev/src/runtime/proc.go)
and [`goready`](https://go.dev/src/runtime/proc.go). Parking saves enough state
to resume the G later and removes it from the running path. A later wake-up
marks the G runnable and puts it onto a run queue. It may resume on a different
M, as long as that M acquires a P.

The source-level entry points are deliberately small:

```text
gopark(G)    → G waits
goready(G)   → G becomes runnable
```

This is conceptual shorthand. The surrounding helpers perform the status
transition, queue insertion, and system-stack work. Read those helpers after
understanding what these two operations promise.

This is why a parked G is not the same thing as a sleeping OS thread. The G is
waiting, while the M and P can continue with another G.

## Follow a blocking syscall

The syscall path makes the M/P distinction especially visible:

```mermaid
flowchart LR
    G["G enters syscall"] --> S["entersyscallblock"]
    S --> R["release P"]
    R --> H["handoffp"]
    H --> M2["another M acquires P"]
    M2 --> RUN["other G runs"]
    G --> X["exitsyscall"]
    X -->|gets a P| RES["G resumes"]
    X -->|no P available| Q["G becomes runnable"]
```

[`entersyscallblock`](https://go.dev/src/runtime/proc.go) saves the G's state
and gives up its P before the M waits in the kernel. [`handoffp`](https://go.dev/src/runtime/proc.go)
starts or wakes another M when work is available. On return,
`exitsyscall` tries to reacquire a P. If it cannot, the G waits in a runnable
state until another M/P pair schedules it.

The critical handoff can be summarized from the syscall path:

```text
P = releasep()
handoffp(P)
G.status = Gsyscall
```

This is conceptual shorthand for the source sequence. It reminds us that the
M can remain in the syscall while the P is made available to other work.

## Read preemption after the basic path

Preemption lets the scheduler pause a running goroutine so another runnable
goroutine can use its P. The paused goroutine can resume later. A **safe point**
is a place where the runtime can pause the goroutine and find the live pointers
it needs for garbage collection. [Go preemption source](https://go.dev/src/runtime/preempt.go#L5)

With **synchronous preemption**, the goroutine reaches a point where its code
checks for a pending preemption request, such as the stack check on entry to
some functions. With **asynchronous preemption**, the runtime can signal the M
currently running the goroutine. If the interrupted instruction is an
asynchronous safe point, the signal handler redirects execution through
`asyncPreempt`, which saves registers and enters the scheduler. This can happen
inside a CPU-bound loop with no function calls. [Safe points and signal handling](https://go.dev/src/runtime/preempt.go#L27) · [Lab 7: Asynchronous preemption](009-asynchronous-preemption/009-asynchronous-preemption.md)

The scheduler also coordinates timers, the network poller, tracing, garbage
collection workers, and deadlock detection. Those concerns explain why
`findRunnable` is larger than a simple local-queue loop.

## What to carry into the lab

The source reading gives the lab a set of predictions:

- Changing `GOMAXPROCS` changes the number of Ps, not the number of goroutines.
- A channel wait should park G without consuming an M for the entire wait.
- A blocking syscall can increase the number of Ms while another M uses the P.
- A runnable G can move between local queues, the global queue, and different
  Ms over its lifetime.
- A CPU-bound G can be preempted even when it does not voluntarily yield.

The next article can test these predictions with scheduler traces and runtime
execution traces, while this article remains the map for interpreting them.
