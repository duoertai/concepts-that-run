# 实验 2：`GOMAXPROCS` 与并行执行

[English](004-gomaxprocs-trace.md) · [实验 1：Goroutine 生命周期](../003-goroutine-lifecycle-trace/003-goroutine-lifecycle-trace.zh-CN.md) · [GMP 源码阅读](../002-gmp-source-reading.zh-CN.md)

分别用一个 P 和两个 P 运行同样的两个 CPU 密集型 goroutine。每个 worker 等待同一个启动信号，执行固定次数的循环，然后返回校验值。`-procs` 设置 `GOMAXPROCS`，决定有多少个 P 可用于执行 Go 代码。两次运行的工作量相同。[Go 运行时文档](https://pkg.go.dev/runtime#GOMAXPROCS)

## 记录两份追踪

在本目录运行[独立 Go 文件](004-gomaxprocs-trace.go)。

```sh
go run 004-gomaxprocs-trace.go -procs 1 -trace procs-1.out
go run 004-gomaxprocs-trace.go -procs 2 -trace procs-2.out
```

两次输出都应显示 `workers=2`，并给出相同的两个校验值。对比时，确保进程至少可以使用两个逻辑 CPU。如果执行区段太短，可以在两条命令里把 `-iterations` 提高到同一个值。

## 在浏览器里找到 worker

```sh
go tool trace procs-1.out
```

查看期间保持命令运行。如果浏览器没有自动打开，请在 Chrome 或 Chromium 中打开终端打印的本机地址。

1. 在首页的 **Event timelines for running goroutines** 下，点击 **View trace by proc**。
2. 在 **STATS** 下方找到 **PROCS** 和 `Proc 0` 轨道。横轴显示从追踪开始经过的时间。每条 `Proc` 轨道代表 Go 调度器的一个 P。双 P 的追踪会多一条 `Proc 1`。
3. 点击标有 `G<id> main.cpuWorker` 的长条色块，在详情面板中查看名称和持续时间。区段挤在一起时，按 `3`，然后在时间线上向上拖动以放大，再按 `1` 切回选择模式。要查两个 worker 的 ID，可以返回首页，打开 **Goroutine analysis → `main.cpuWorker`**。表中的 ID 对应本次追踪时间线上的 `G<id>`。
4. 在另一个终端运行 `go tool trace procs-2.out`，重复上述步骤。看完后在两个终端分别按 `Ctrl+C` 退出。

[Go 追踪查看器使用示例](https://go.dev/blog/flight-recorder)

## 比较执行区段

| 运行配置 | 在 **View trace by proc** 中观察什么 |
| --- | --- |
| `-procs 1` | 两个 worker 的执行区段都在 `Proc 0`。任意时刻，最多只有其中一个 worker 处于运行状态。 |
| `-procs 2` | 找到 `Proc 0` 上一个 worker 的执行区段和 `Proc 1` 上另一个 worker 的执行区段，观察它们在横轴上是否覆盖同一段时间。 |

同一个 worker 在一次追踪中可以有多个执行区段。即使它在另一个 P 上恢复运行，也可以用 `G<id>` 标签继续追踪。两条 P 轨道上的执行区段重叠，表示 Go 运行时在这段时间内将两个 worker 都记录为运行状态。操作系统独立调度底层线程。[Go 追踪查看器轨道说明](https://go.dev/src/internal/trace/traceviewer/http.go)

在 `darwin/arm64` 上使用 Go 1.27.5 做了一次对比。单 P 的追踪中，两个 worker 的区段没有重叠。双 P 的追踪中，有一对区段重叠了约 25 毫秒。

继续阅读[实验 3：本地可运行队列](../005-local-runnable-queue/005-local-runnable-queue.zh-CN.md)。
