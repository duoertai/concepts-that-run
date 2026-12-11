# Goroutine 与 Go 的 G–M–P 调度器

[English](001-goroutines-and-gmp.md) · [Go 概述](../001-go-overview/go-overview.zh-CN.md) · [操作系统线程与调度](../../002-operating-system-overview/operating-system-overview.zh-CN.md)

## 什么是 goroutine？

Goroutine 是由 Go 运行时管理的并发执行单元。它有自己的栈和保存下来的执行状态。同一进程中的 goroutine 共享内存。一个 goroutine 等待结束后，可能在另一个操作系统线程上继续运行。Go 运行时可以把许多 goroutine 调度到一组操作系统线程上。[Go 调度器与栈](https://go.dev/src/runtime/HACKING#hdr-Scheduler_structures)

## 它与 Java 线程有什么区别？

| 执行单元 | 谁负责调度？ | 等待期间会发生什么？ |
| --- | --- | --- |
| Java 平台线程 | 操作系统调度底层线程，平台线程通常与操作系统线程一一对应。 | 阻塞操作可能让操作系统线程睡眠。该线程仍与平台线程绑定。 |
| Java 虚拟线程 | Java 运行时将虚拟线程调度到作为载体的平台线程上。 | 许多阻塞操作允许运行时把虚拟线程从载体上卸下，再复用载体。 |
| Go goroutine | Go 运行时把 goroutine 调度到操作系统线程上。 | 等待通道或可轮询的网络套接字时，运行时可以暂停这个 goroutine，让线程执行其他任务。 |

[Java Thread API](https://docs.oracle.com/en/java/javase/21/docs/api/java.base/java/lang/Thread.html) · [Java 虚拟线程](https://docs.oracle.com/en/java/javase/21/core/virtual-threads.html) · [Go 运行时网络轮询器](https://go.dev/src/runtime/netpoll.go)

用户态和内核态描述的是 CPU 的权限级别，而不是不同种类的线程。Java 线程和 Go goroutine
执行应用代码时都处于用户态。系统调用会进入内核态，操作系统可能在内核中阻塞底层操作系统线程。
对于通道等待或由运行时集成的网络等待，Go 可以挂起 G，避免占用 M；但真正的阻塞式系统调用仍会占用 M，
直到运行时把它的 P 交给另一个 M。

与为每个任务分配一个 Java 平台线程相比，Go 可以用更少的操作系统线程维持大量尚未完成的等待任务。Goroutine 的栈起始较小，按需增长。挂起的 goroutine 可以保留自己的栈，无需在整个生命周期中占用一个操作系统线程。对于大量时间花在等待上的负载，例如需要调用下游服务的请求，这可以提高吞吐量。Java 虚拟线程也采用类似的扩展方式。对于 CPU 密集型负载，吞吐量取决于可用的 CPU 算力和每个任务的计算量。

在 Go 1.27.5 中，尚未计入平台调整的栈大小下限为 2 KiB。运行时可以调整初始栈大小，goroutine 运行时也可以按需扩展栈。栈、执行状态以及 goroutine 持有引用而保持可达的对象，都占用内存。[Go 栈大小的实现](https://go.dev/src/runtime/stack.go)

## 什么是 G–M–P？

操作系统决定哪些线程获得 CPU 时间。在 Go 程序内部，运行时决定每个线程执行哪个 goroutine。G–M–P 是这个调度模型中的三个角色。

- **G（goroutine）**是要执行的任务，包含自己的栈和保存的执行状态。
- **M（machine）**是实际执行任务的操作系统线程。
- **P（processor，逻辑处理器）**代表一个执行 Go 代码的名额，持有本地 goroutine 队列等运行时资源。M 需要持有 P 才能运行 G。

**可运行**的 goroutine 已经准备好，可以由调度器安排执行。[Go 调度器术语](https://go.dev/src/runtime/proc.go#L25)

## G、M、P 各自负责什么？

```mermaid
flowchart TB
    subgraph HW["CPU 算力"]
        C1["CPU 1"]
        C2["CPU 2"]
        C3["CPU 3"]
    end

    OS["操作系统调度器"]
    C1 --> OS
    C2 --> OS
    C3 --> OS

    OS -->|调度| M1["M1<br/>操作系统线程"]
    OS -->|调度| M2["M2<br/>操作系统线程"]

    subgraph RT["Go 运行时"]
        GRQ["全局可运行队列<br/>G7 · G8"]
        P1["P1<br/>本地队列：G1 · G2"]
        P2["P2<br/>本地队列：G4 · G5"]
        G3["G3<br/>正在运行"]
        G6["G6<br/>正在运行"]

        GRQ -.->|需要时补充| P1
        GRQ -.->|需要时补充| P2
        P1 -->|选择| G3
        P2 -->|选择| G6
    end

    M1 -->|持有| P1
    M2 -->|持有| P2
    M1 -.->|执行| G3
    M2 -.->|执行| G6
```

这张图从硬件向上展示了调度关系。操作系统调度器负责调度 M，也就是操作系统线程。
M 必须先持有一个 P 才能执行 Go 代码。每个 P 都有自己的本地可运行队列，保存多个 G；
本地队列为空时，也可以从全局队列获取任务。如果 CPU 算力足够，多组 M/P 可以并行执行 Go 代码。

如果正在运行的 G3 需要等待通道，运行时会暂停它，这叫**挂起**（parking）。P 随后可以
选择 G1，因此同一个 M 可以继续执行其他 Go 工作。

资源放在 P 上后，原来的 M 阻塞在系统调用中时，另一个 M 可以使用这些资源。每个 P 持有本地队列，也让运行时能在本地完成许多调度操作。`GOMAXPROCS` 决定运行时有多少个 P。只有一个 P 时，goroutine 可以轮流执行 Go 代码。有多个 P 且 CPU 算力充足时，它们可以并行执行。进程还可以有额外的操作系统线程在执行系统调用、调用 C 代码或等待任务。
[Go 运行时调度说明](https://go.dev/src/runtime/HACKING#hdr-Scheduler_structures) · [GOMAXPROCS](https://pkg.go.dev/runtime#GOMAXPROCS)

只有一个 P 时，两个 goroutine 仍然可以通过轮流执行共同推进，但同一时刻只有一个 goroutine 能执行 Go 代码。
创建 goroutine 的成本虽然较低，但它执行的工作仍然会消耗资源。因此，worker pool 的并发度应该由它消耗的资源决定，
例如数据库连接、内存、下游服务容量或 CPU 时间。对于 CPU 密集型任务，可以从可用 CPU 算力出发，再测量吞吐量和排队延迟。

## 跟踪一个 goroutine 从创建到唤醒

1. **可运行。** `go` 语句创建一个 goroutine，使其可以被调度。新的 G 通常先进入调用方所在 P 的调度路径。[Go 规范中的 go 语句](https://go.dev/ref/spec#Go_statements) · [调度器源码](https://go.dev/src/runtime/proc.go)
2. **运行中。** 持有 P 的 M 选中这个 G。它可以从本地队列、全局队列取任务，也可以通过**工作窃取**从其他 P 的队列取任务。运行时还可以在安全点抢占正在运行的 goroutine，让另一个 G 获得执行机会。[调度器源码](https://go.dev/src/runtime/proc.go) · [Go 的异步抢占](https://go.dev/doc/go1.14#runtime)
3. **等待。** 等待的类型决定了底层线程会怎样。

   | G 在等待什么？ | 等待期间哪些任务可以运行？ |
   | --- | --- |
   | 通道上暂时没有值可接收 | Go 挂起该 G。原来的 M 和 P 可以运行另一个 G。 |
   | 由轮询器管理的网络套接字 | Go 可以挂起该 G，等操作系统报告 I/O 就绪。运行时可以用可用的线程执行其他 G。 |
   | 阻塞式系统调用 | 该 M 被系统调用占用。运行时可以把 P 交给另一个 M 使用。 |

   [Go 调度器的挂起机制](https://go.dev/src/runtime/HACKING#hdr-Synchronization) · [网络轮询](https://go.dev/src/runtime/netpoll.go) · [系统调用处理](https://go.dev/src/runtime/proc.go)

区分挂起的 G 和阻塞的 M 很重要。等待通道或可轮询网络时，运行时挂起 G，M 可以执行其他任务。
阻塞式系统调用会占用 M，因此运行时可以把它的 P 交给另一个 M，让其他 goroutine 继续推进。

4. **重新可运行。** 满足等待条件的通道操作会让挂起的 G 再次进入可运行状态。持有 P 的 M 选中它后，它就可以继续运行，也可能换到另一个操作系统线程上。[Go 调度器的唤醒机制](https://go.dev/src/runtime/HACKING#hdr-Synchronization)

主 goroutine 协调 worker 时，也需要明确的完成路径。即使其他 goroutine 仍然可以运行，`main` 返回也会结束整个进程。
[Go 规范中的程序执行](https://go.dev/ref/spec#Program_execution)

挂起的 goroutine 也可能泄漏。例如消费者提前退出后，发送方可能永远等待。它的栈还可能让一些对象保持可达。
设计完成和取消路径时，应确保阻塞操作真的能观察到这些信号，例如使用同时监听取消信号的 `select`。
[Go 流水线与取消](https://go.dev/blog/pipelines)
