# 实验 5：P 之间的工作窃取

[English](007-work-stealing.md) · [实验 4：溢出到全局队列](../006-global-runnable-queue/006-global-runnable-queue.zh-CN.md) · [实验 3：本地可运行队列](../005-local-runnable-queue/005-local-runnable-queue.zh-CN.md) · [GMP 源码阅读](../002-gmp-source-reading.zh-CN.md)

沿用实验 3 的 64 个 worker。先只使用一个 P，让所有 worker 都在 P0 上创建，且这批工作能放进它的本地队列。创建循环结束后，调用 `runtime.GOMAXPROCS(2)`，让一个初始队列为空的 P 加入。观察有没有在 P0 上创建并在 P1 上**首次执行**的 worker。[独立 Go 文件](007-work-stealing.go)

## 构建并记录

在实验目录中用同一个 shell 运行以下命令。实验进程应能使用两个逻辑 CPU。

```sh
lab_dir=$(mktemp -d)
go build -o "$lab_dir/work-stealing" 007-work-stealing.go
GOMAXPROCS=1 GODEBUG=schedtrace=10 "$lab_dir/work-stealing" \
  -trace "$lab_dir/work-stealing.out" 2>"$lab_dir/work-stealing.sched"
head "$lab_dir/work-stealing.sched"
```

在调整后的快照中寻找 `gomaxprocs=2` 以及两个本地队列的长度。一次采样记录了 `runqueue=0 [ 27 23 ]`。在该时刻，两个 P 的本地队列中都有工作，全局队列为空。

## 在浏览器里找到 P1 上的 worker

```sh
go tool trace "$lab_dir/work-stealing.out"
```

如果浏览器没有自动打开，把终端打印的本机地址粘贴到 Chrome 或 Chromium 中。

1. 在首页的 **Event timelines for running goroutines** 下，点击 **View trace by proc**。
2. 在 **PROCS** 中找到 `Proc 0` 和 `Proc 1`。选择 `Proc 1` 上靠前的 `G<id> main.queueWorker` 区段，记下 ID。按 `3` 并向上拖动可以放大，再按 `1` 切回选择模式。
3. 返回首页，从 **User-defined regions** 中找到 `enqueue burst` 和 `enable second P` 两个阶段。看完后在运行查看器的终端按 `Ctrl+C` 退出。

## 确认 worker 首次运行的位置

把命令里的 `39` 换成你在追踪中找到的 ID。

```sh
go tool trace -d=parsed "$lab_dir/work-stealing.out" | grep 'GoID=39 '
```

读取该 `GoID` 的创建事件和**第一条** `Runnable->Running` 事件的 P 字段。一次运行中，worker 39 的这两个事件如下，省略了无关字段。

```text
P=0  GoID=39  NotExist->Runnable
P=1  GoID=39  Runnable->Running
```

在那次运行中，全部 64 个 worker 都在 P0 上创建，有 32 个在 P1 上首次运行。首次运行事件显示每个 worker 从哪个 P 开始执行。较晚的执行区段也可能是 worker 被抢占后恢复运行的位置。

## 对照 `runqsteal`

Go 运行时先把每个 worker 放到创建它的 P 上。加入 P1 时，P0 的现有队列会保留。空闲的 P 寻找工作时，`stealWork` 可以调用 `runqsteal`，从另一个 P 的队列中取走约一半的 goroutine，运行其中一个，把其余放入自己的本地队列。创建事件、首次运行事件、小批量工作和队列采样共同为这条路径提供了间接证据。如果要直接记录每次窃取，需要在运行时内部增加观测点。[Worker 创建](https://go.dev/src/runtime/proc.go#L5334) · [P 数量调整](https://go.dev/src/runtime/proc.go#L6081) · [工作窃取实现](https://go.dev/src/runtime/proc.go#L7781)

继续阅读[实验 6：阻塞系统调用与 P 的移交](../008-blocking-syscall-handoff/008-blocking-syscall-handoff.zh-CN.md)。
