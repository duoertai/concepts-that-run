# 从 Go 运行时源码阅读 G–M–P 调度器

[English](002-gmp-source-reading.md) · [Goroutine 与 G–M–P](001-goroutines-and-gmp.zh-CN.md) · [Go 概述](../001-go-overview/go-overview.zh-CN.md)

上一篇文章建立了调度模型。这篇文章把模型对应到运行时源码，跟踪一个 goroutine 从创建、
调度、等待到唤醒的路径，而不是把 `runtime` 当成一组互不相关的实现细节。

运行时内部实现会随 Go 版本变化。本文以本系列使用的 Go 1.27.5 工具链为准。阅读其他版本时，
应该先切换到对应版本的源码，并预期函数名或调度启发式可能发生变化。

## 先读运行时自己的术语

先阅读 [`runtime/HACKING.md`](https://go.dev/src/runtime/HACKING#hdr-Scheduler_structures)。
这是运行时对调度器的说明：

- **G** 是 goroutine 以及它的执行状态。
- **M** 是操作系统线程，可以执行 Go 代码、运行时代码、系统调用，也可以处于空闲状态。
- **P** 是执行用户 Go 代码所需的资源，包括调度和内存分配状态。P 的数量恰好等于 `GOMAXPROCS`。

调度器的核心工作，是让一个 G 在持有 P 的 M 上执行。这也说明 P 不只是 CPU 核心的另一个名字。
P 是可以在 M 之间转移的运行时资源，本地状态则用于减少竞争。

```mermaid
flowchart LR
    G["G<br/>任务与用户栈"] --> S["调度器匹配"]
    M["M<br/>操作系统线程"] --> S
    P["P<br/>执行资源"] --> S
    S --> R["M 持有 P<br/>执行 G"]
```

同一份文档还介绍了每个 M 对应的系统 goroutine `g0`，以及 `gsignal`。
`getg()` 不一定表示当前用户 goroutine。当运行时在系统栈或信号栈上执行时，
它可能返回 `g0` 或 `gsignal`；要取得当前用户 G，通常使用 `getg().m.curg`。

## 查看数据结构

接着阅读 [`runtime/runtime2.go`](https://go.dev/src/runtime/runtime2.go) 中的定义。
不必记住每个字段，先关注能够解释状态变化的字段：

| 对象 | 值得跟踪的字段 | 作用 |
| --- | --- | --- |
| `g` | `sched`、原子状态、`m`、栈边界 | G 可以保存寄存器和栈位置，之后继续执行。 |
| `m` | `curg`、`g0`、`p`、系统调用状态 | M 可以在用户 G、运行时工作和系统调用之间切换。 |
| `p` | 本地运行队列、`runnext`、分配器状态 | P 持有本地调度和分配资源。 |
| `schedt` | 全局运行队列、空闲 M/P 列表、计数器 | 全局状态连接各个本地调度决策。 |

这些声明把所有关系具体化了。下面是 [`runtime2.go`](https://go.dev/src/runtime/runtime2.go#L471) 中的缩短片段：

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

片段有意省略了其他字段。`g.sched` 保存执行状态，`m.curg` 表示 M 当前运行的 G，
而 `p.runq` 是让 P 能参与调度的本地队列。

源码还揭示了一个重要的生命周期细节。`g`、`m`、`p` 对象在堆上分配，保持类型稳定，
而不是像普通短生命周期对象一样被释放。G 执行结束后，它的对象可以放回空闲列表并复用。

## 跟踪 goroutine 的创建

从语言层面的 `go` 语句开始，沿着运行时路径阅读 [`newproc1`](https://go.dev/src/runtime/proc.go)：

1. 运行时尽可能从当前 P 的空闲列表中取得可复用的 G。
2. 如果没有可复用对象，就创建 G 和一个较小的初始用户栈。
3. 初始化保存的栈和程序计数器状态，让 G 能从目标函数开始执行，并最终通过运行时退出路径返回。
4. 调用方把新的 G 放入本地或全局运行队列。

实现的核心函数是 [`newproc1`](https://go.dev/src/runtime/proc.go#L5352)。为了便于理解，它的作用可以概括为：

```text
new G := newproc1(...)
enqueue(new G)
```

这是概念化的简写，并非逐字复制的源码片段。

关键边界是，创建 G 不等于立即执行 G。创建操作只会让 G 进入可运行状态，之后还要由持有 P 的 M 选中它。

## 跟踪一次调度

主要路径是 [`schedule`](https://go.dev/src/runtime/proc.go)、
[`findRunnable`](https://go.dev/src/runtime/proc.go) 和
[`execute`](https://go.dev/src/runtime/proc.go)：

```mermaid
flowchart LR
    N["新建 G"] --> Q["本地或全局运行队列"]
    Q --> F["findRunnable"]
    F --> E["execute"]
    E --> R["G 在 M + P 上运行"]
    F -.-> W["工作窃取"]
    F -.-> NP["网络轮询与定时器"]
```

`schedule` 在 M 的系统栈上运行，并向 `findRunnable` 请求工作。
`findRunnable` 组合了多种策略，而不是简单地按照一个固定的队列顺序运行。
它的分支会处理本地任务、全局任务、定时器、网络轮询、特殊运行时工作，以及从其他 P 窃取任务。
阅读源码时，应把它理解成一组不变量和回退路径，而不是一个很短的队列算法。

从选择任务到开始执行的交接，可以在 [`proc.go`](https://go.dev/src/runtime/proc.go#L3346) 中看到两个小片段：

```go
gp, inheritTime, tryWakeP := findRunnable()
```

```go
mp.curg = gp
gp.m = mp
casgstatus(gp, _Grunnable, _Grunning)
```

第一段请求可运行的任务。第二段记录 M 当前拥有的 G，并在跳转到 G 保存的执行状态前，
把 G 从可运行状态改为运行状态。

`execute` 把选中的 G 设置为 M 当前的用户 goroutine，并跳转到它保存的执行状态。
当 G 主动让出、阻塞、被抢占或退出时，控制权会回到系统栈上的调度器。

## 跟踪挂起与唤醒

对于通道和同步等待，可以继续阅读 [`gopark`](https://go.dev/src/runtime/proc.go) 和
[`goready`](https://go.dev/src/runtime/proc.go)。挂起会保存足够的状态以便稍后恢复，
并把 G 从运行路径中移出。唤醒后，G 会重新变为可运行状态并进入某个运行队列。
只要另一个 M 获得 P，它就可能在不同的 M 上继续执行。

源码中的入口函数很小：

```text
gopark(G)    → G 等待
goready(G)   → G 重新可运行
```

这是概念化的简写。周围的辅助函数负责状态转换、插入队列以及系统栈上的工作。
理解这两个操作的职责后，再继续阅读这些辅助函数会更容易。

因此，挂起的 G 不等于休眠的操作系统线程。等待的是 G，而 M 和 P 可以继续执行其他 G。

## 跟踪阻塞式系统调用

系统调用路径最能体现 M 和 P 的区别：

```mermaid
flowchart LR
    G["G 进入系统调用"] --> S["entersyscallblock"]
    S --> R["释放 P"]
    R --> H["handoffp"]
    H --> M2["另一个 M 获得 P"]
    M2 --> RUN["其他 G 继续运行"]
    G --> X["exitsyscall"]
    X -->|获得 P| RES["G 恢复运行"]
    X -->|没有可用 P| Q["G 进入可运行状态"]
```

[`entersyscallblock`](https://go.dev/src/runtime/proc.go) 保存 G 的状态，并在 M 进入内核等待前释放 P。
[`handoffp`](https://go.dev/src/runtime/proc.go) 会在存在工作时启动或唤醒另一个 M。系统调用返回后，
`exitsyscall` 尝试重新获得 P。如果暂时得不到，G 会保持可运行状态，等待其他 M/P 组合调度它。

系统调用路径中的关键交接可以概括为：

```text
P = releasep()
handoffp(P)
G.status = Gsyscall
```

这是对源码顺序的概念化简写，提醒我们 M 可以继续停留在系统调用中，而 P 已经交给其他任务使用。

## 在基础路径之后阅读抢占

抢占让调度器暂停正在运行的 goroutine，把它占用的 P 交给其他可运行的 goroutine。被暂停的 goroutine 之后可以继续执行。
**安全点**是运行时可以暂停 goroutine，并找到垃圾回收所需的存活指针的位置。[Go 抢占源码](https://go.dev/src/runtime/preempt.go#L5)

**同步抢占**发生在 goroutine 执行到会检查抢占请求的位置时，例如进入某些函数时的栈检查。**异步抢占**可以由运行时向正在执行该 goroutine 的 M 发送信号触发。如果被中断的指令位于异步安全点，信号处理程序会把执行转到 `asyncPreempt`，保存寄存器并进入调度器。没有函数调用的 CPU 密集型循环也可以在执行途中被抢占。[安全点与信号处理](https://go.dev/src/runtime/preempt.go#L27) · [实验 7：异步抢占](009-asynchronous-preemption/009-asynchronous-preemption.zh-CN.md)

调度器还要同时协调定时器、网络轮询器、追踪、垃圾回收 worker 和死锁检测。
这也是 `findRunnable` 远比简单的本地队列循环更复杂的原因。

## 为后续实验保留的预测

读完源码后，实验应该能够验证这些预测：

- 修改 `GOMAXPROCS` 会改变 P 的数量，不会改变 goroutine 的数量。
- 通道等待应该挂起 G，而不是让 M 在整个等待期间被占用。
- 阻塞式系统调用可能增加 M 的数量，同时让另一个 M 使用 P。
- 可运行的 G 可能在生命周期中经过本地队列、全局队列，并换到不同的 M 上。
- CPU 密集型 G 即使不主动让出，也可能被抢占。

下一篇文章可以使用调度器日志和运行时执行追踪验证这些预测，而本文提供解释实验结果所需的源码地图。
