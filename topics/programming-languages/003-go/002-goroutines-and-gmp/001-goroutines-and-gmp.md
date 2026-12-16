# Goroutines and Go’s G–M–P Scheduler

[简体中文](001-goroutines-and-gmp.zh-CN.md) · [Go overview](../001-go-overview/go-overview.md) · [OS threads and scheduling](../../002-operating-system-overview/operating-system-overview.md)

## What is a goroutine?

A goroutine is a unit of concurrent execution managed by the Go runtime. It
has its own stack and saved execution state. Goroutines in the same process
share memory, and one goroutine can resume on a different OS thread after
it waits. The runtime can schedule many goroutines across a pool of OS
threads. [Go scheduler and stacks](https://go.dev/src/runtime/HACKING#hdr-Scheduler_structures)

## How does it compare with a Java thread?

| Execution unit | Who schedules it? | What happens while it waits? |
| --- | --- | --- |
| Java platform thread | The OS schedules its underlying OS thread, typically mapped one to one. | A blocking operation can put the OS thread to sleep. That thread remains tied to the platform thread. |
| Java virtual thread | The Java runtime schedules virtual threads on platform threads called carriers. | Many blocking operations let the runtime unmount the virtual thread and reuse its carrier. |
| Go goroutine | The Go runtime schedules goroutines on OS threads. | The runtime can suspend a goroutine waiting on a channel or a pollable network socket and let the thread run other work. |

[Java Thread API](https://docs.oracle.com/en/java/javase/21/docs/api/java.base/java/lang/Thread.html) · [Java virtual threads](https://docs.oracle.com/en/java/javase/21/core/virtual-threads.html) · [Go runtime network poller](https://go.dev/src/runtime/netpoll.go)

User mode and kernel mode describe CPU privilege levels, not different kinds
of threads. Java threads and Go goroutines execute application code in user
mode. A system call crosses into kernel mode, where the operating system may
block the underlying OS thread. Go can avoid tying up an M for a channel or
runtime-integrated network wait by parking the G, but a truly blocking system
call still occupies the M until the runtime hands its P to another M.

Compared with dedicating a Java platform thread to each task, Go can keep
many waiting tasks in flight with fewer OS threads. Goroutine stacks start
small and grow as needed, and a suspended goroutine can keep its stack
without reserving an OS thread for its entire lifetime. That can improve
throughput for work that spends much of its time waiting, such as serving
requests that call downstream services. Java virtual threads provide a
similar scaling model. For CPU-bound work, throughput depends on available
CPU capacity and the work each task performs.

In Go 1.27.5, the base stack minimum is 2 KiB before platform-specific
adjustments. The runtime can adapt the starting size, and the stack can
grow as the goroutine runs. Its stack, execution state, and any objects
it keeps reachable all contribute to its footprint.
[Go stack sizing](https://go.dev/src/runtime/stack.go)

## What is G–M–P?

The operating system decides which threads get CPU time. Within a Go
program, the runtime decides which goroutine each thread should run.
G–M–P names the three pieces of that decision.

- **G (goroutine)** is the work to run, along with its stack and saved
  execution state.
- **M (machine)** is the operating system thread that does the work.
- **P (processor)** is a slot for running Go code, with runtime resources
  such as a local queue of goroutines. An M needs to hold a P to run a G.

A **runnable** goroutine is ready for the scheduler to run it.
[Go scheduler terminology](https://go.dev/src/runtime/proc.go#L25)

## What G, M, and P do

```mermaid
flowchart TB
    subgraph HW["CPU capacity"]
        C1["CPU 1"]
        C2["CPU 2"]
        C3["CPU 3"]
    end

    OS["OS scheduler"]
    C1 --> OS
    C2 --> OS
    C3 --> OS

    OS -->|schedules| M1["M1<br/>OS thread"]
    OS -->|schedules| M2["M2<br/>OS thread"]

    subgraph RT["Go runtime"]
        GRQ["Global runnable queue<br/>G7 · G8"]
        P1["P1<br/>local queue: G1 · G2"]
        P2["P2<br/>local queue: G4 · G5"]
        G3["G3<br/>running"]
        G6["G6<br/>running"]

        GRQ -.->|fills when needed| P1
        GRQ -.->|fills when needed| P2
        P1 -->|selects| G3
        P2 -->|selects| G6
    end

    M1 -->|holds| P1
    M2 -->|holds| P2
    M1 -.->|executes| G3
    M2 -.->|executes| G6
```

The diagram shows the scheduler relationship from hardware upward. The OS
scheduler schedules M, the OS threads. An M must hold a P before it can
execute Go code. Each P owns a local runnable queue of G values, while the
global queue can provide work when a local queue is empty. With enough CPU
capacity, multiple M/P pairs can execute Go code in parallel.

If running G3 has to wait on a channel, the runtime suspends it, which is
called **parking**. P can then select G1, so the same M can continue with
other Go work.

Giving those resources to the P lets another M use them when the original M
gets stuck in a system call. Per-P queues also let the runtime keep much of
its scheduling work local. `GOMAXPROCS` sets how many Ps the runtime has.
With one P, goroutines can take turns executing Go code. With multiple Ps
and enough CPU capacity, they can execute in parallel. The process may
have additional OS threads doing syscalls, calling C, or waiting for work.
[Go runtime scheduler notes](https://go.dev/src/runtime/HACKING#hdr-Scheduler_structures) · [GOMAXPROCS](https://pkg.go.dev/runtime#GOMAXPROCS)

With one P, two goroutines can both make progress by taking turns, but only
one can execute Go code at a time. Creating goroutines is cheap, but the work
they perform still consumes resources. A worker pool should therefore be
bounded by the resource it consumes, such as database connections, memory,
downstream capacity, or CPU time. For CPU-bound work, start with available
CPU capacity and measure throughput and queueing delay.

## Follow a goroutine from creation to wake-up

1. **Runnable.** A `go` statement creates a goroutine and makes it eligible
   to run. The new G normally enters the scheduling path associated with the
   caller’s P. [Go spec on go statements](https://go.dev/ref/spec#Go_statements) · [Scheduler source](https://go.dev/src/runtime/proc.go)
2. **Running.** An M holding a P picks up the G. It can find work in its
   local queue, the global queue, or another P’s queue through **work
   stealing**. The runtime can also preempt a running goroutine at a safe
   point and give another G a turn. [Scheduler source](https://go.dev/src/runtime/proc.go) · [Go asynchronous preemption](https://go.dev/doc/go1.14#runtime)
3. **Waiting.** The kind of wait determines what happens to the thread.

   | What the G waits on | What can run in the meantime? |
   | --- | --- |
   | A channel receive with no value available | Go parks the G. The same M and P can run another G. |
   | A network socket managed by the poller | Go can park the G until the OS reports readiness. The runtime can run other Gs on the available threads. |
   | A blocking system call | The M is occupied by the call. The runtime can make its P available to another M. |

   [Go scheduler notes on parking](https://go.dev/src/runtime/HACKING#hdr-Synchronization) · [Network polling](https://go.dev/src/runtime/netpoll.go) · [Syscall handling](https://go.dev/src/runtime/proc.go)

The distinction between a parked G and a blocked M matters. A channel or
pollable-network wait parks the G so the M can run other work. A blocking
system call occupies the M, so the runtime can hand its P to another M and
keep other goroutines moving.

4. **Runnable again.** A channel operation that satisfies the wait makes the
   parked G eligible to run again. It can resume when an M with a P picks it
   up, potentially on a different OS thread.
   [Go scheduler notes on waking goroutines](https://go.dev/src/runtime/HACKING#hdr-Synchronization)

The main goroutine must also have an explicit completion path when it
coordinates workers. Returning from `main` ends the process, even if other
goroutines could still run.
[Go spec on program execution](https://go.dev/ref/spec#Program_execution)

A parked goroutine can leak when, for example, a sender waits forever after
its consumer exits. Its stack can keep objects reachable. Completion and
cancellation paths should be designed so the blocked operation actually
observes them, such as a `select` that also listens for cancellation.
[Go pipelines and cancellation](https://go.dev/blog/pipelines)
