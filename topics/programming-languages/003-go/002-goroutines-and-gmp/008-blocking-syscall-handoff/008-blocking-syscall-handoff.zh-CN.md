# 实验 6：阻塞系统调用与 P 的移交

[English](008-blocking-syscall-handoff.md) · [实验 5：工作窃取](../007-work-stealing/007-work-stealing.zh-CN.md) · [GMP 源码阅读](../002-gmp-source-reading.zh-CN.md#跟踪阻塞式系统调用)

在 `GOMAXPROCS=1` 的条件下，对比等待接收通道数据的 goroutine，以及在空管道上因 `syscall.Read` 而阻塞的 goroutine。每次运行中，等待者都会在尝试进入等待前发出信号，让另一个 goroutine 开始进行 CPU 计算。计算完成后，主 goroutine 解除等待。[独立 Go 文件](008-blocking-syscall-handoff.go)

## 记录两种等待

在 macOS 或 Linux 上，从实验目录运行以下命令。系统调用模式直接使用 `syscall.Pipe` 和 `syscall.Read`，使管道读取可以阻塞调用它的操作系统线程。两次运行应输出相同的校验值。

```sh
lab_dir=$(mktemp -d)
go run 008-blocking-syscall-handoff.go -mode channel -trace "$lab_dir/channel-wait.out"
go run 008-blocking-syscall-handoff.go -mode syscall -trace "$lab_dir/syscall-wait.out"
```

## 对比 P 视图与线程视图

先打开系统调用的追踪，并在查看期间保持命令运行。如果浏览器没有自动打开，把终端打印的本机地址粘贴到 Chrome 或 Chromium 中。

```sh
go tool trace "$lab_dir/syscall-wait.out"
```

1. 在首页点击 **View trace by proc**。在 **STATS** 下方找到 **PROCS → Proc 0**，在时间线开头附近找 `main.syscallWaiter`，随后在同一个 P 上找 `main.progressWorker`。按 `3` 并向上拖动可放大，再按 `1` 选择区段。
2. 返回首页，打开 **View trace by thread**。找到 `main.syscallWaiter` 的区段和它下方的 `syscall` 色块。点击该色块查看持续时间和读取操作的调用栈。在另一条 **Thread** 轨道上找到 `main.progressWorker`，观察它的执行区段是否与读取操作在横轴上重叠。如果标签太挤，可以在 **Goroutine analysis** 中查找 `main.syscallWaiter` 和 `main.progressWorker` 的 ID。
3. 在终端按 `Ctrl+C`，然后运行 `go tool trace "$lab_dir/channel-wait.out"`。找到等待前后的 `main.channelWaiter`，再找到它挂起时正在运行的 `main.progressWorker`。比较它们所在的 **Thread** 轨道。看完后，再按一次 `Ctrl+C` 退出。

在 macOS 上使用 Go 1.27.5 进行了三轮测试。通道等待者和计算 worker 使用了同一个 M。系统调用中，原来的 M 还在等待读取时，另一个 M 执行了计算 worker。两种情况下，计算 worker 都在 P0 上执行。

## 用运行时事件验证移交

用 **Goroutine analysis** 查找两个 ID。下面的命令使用一次系统调用实验中的计算 worker `8` 和等待者 `9`。请换成你自己的追踪里的 ID。[Go 追踪工具文档](https://go.dev/src/cmd/trace/doc.go)

```sh
go tool trace -d=parsed "$lab_dir/syscall-wait.out" | grep -E 'GoID=(8|9) |ProcID=0 '
```

该次运行中，这些事件按下列顺序出现，省略了无关字段。

```text
M=8495767168  P=0  GoID=9  Running->Syscall
M=6161608704  P=0  GoID=8  Runnable->Running
M=8495767168  P=0  GoID=9  Syscall->Runnable
```

中间的事件发生时，等待者仍在系统调用内。它与进入系统调用的事件同样使用 `P=0`，但 `M` 不同。在通道追踪中，对应的进入等待事件是 `Running->Waiting`，原因为 `chan receive`。G 挂起后，它原来的 M 可以执行其他 Go 工作。阻塞读取会占住 M，运行时可以通过 `retake` 收回 P0，再通过 `handoffp` 将它交给另一个 M。[通道挂起路径](https://go.dev/src/runtime/proc.go#L4265) · [系统调用期间收回 P 的路径](https://go.dev/src/runtime/proc.go#L6681)

继续阅读[实验 7：异步抢占](../009-asynchronous-preemption/009-asynchronous-preemption.zh-CN.md)。
