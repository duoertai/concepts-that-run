# 实验 3：本地可运行队列

[English](005-local-runnable-queue.md) · [实验 2：`GOMAXPROCS` 与并行执行](../004-gomaxprocs-trace/004-gomaxprocs-trace.zh-CN.md) · [GMP 源码阅读](../002-gmp-source-reading.zh-CN.md)

在 `GOMAXPROCS=1` 的情况下，由一个生产者批量启动 64 个 CPU 密集型 goroutine，让待执行的工作积压在唯一的 P 上。调度器快照显示有多少 goroutine 在排队，执行追踪显示它们何时运行。[独立 Go 文件](005-local-runnable-queue.go)

## 构建并运行

先构建程序，再用 `GODEBUG=schedtrace=10` 运行，以便大约每 10 毫秒采样一次实验进程。在实验目录中用同一个 shell 运行以下命令。[调度诊断文档](https://go.dev/src/runtime/extern.go)

```sh
lab_dir=$(mktemp -d)
go build -o "$lab_dir/local-queue" 005-local-runnable-queue.go
GOMAXPROCS=1 GODEBUG=schedtrace=10 "$lab_dir/local-queue" \
  -trace "$lab_dir/local-queue.out" 2>"$lab_dir/local-queue.sched"
head "$lab_dir/local-queue.sched"
```

## 读取队列长度

在 `SCHED` 行里，`runqueue=` 是全局队列长度，紧随其后的第一个方括号列表按 P 的顺序给出本地队列长度。只有一个 P 时，列表里只有 `Proc 0` 对应的一个数字。本地计数不包括独立的 `runnext` 槽位。[快照实现](https://go.dev/src/runtime/proc.go#L6950)

一次运行在 14 毫秒时记录了 `runqueue=0 [ 55 ]`，在 99 毫秒时记录了 `runqueue=0 [ 2 ]`。两次采样中全局队列都为空，而 P0 的本地积压从 55 降到了 2。具体数值取决于采样时机。如果 worker 结束得太快，可以增大 `-iterations`。

## 在浏览器里找到 worker

```sh
go tool trace "$lab_dir/local-queue.out"
```

保持命令运行。如果浏览器没有自动打开，把终端打印的本机地址粘贴到 Chrome 或 Chromium 中。

1. 在首页的 **Event timelines for running goroutines** 下，点击 **View trace by proc**。
2. 在 **STATS** 下方找到 **PROCS** 和 `Proc 0` 轨道。点击标有 `G<id> main.queueWorker` 的色块，查看它的持续时间。按 `3` 并在时间线上向上拖动可以放大，再按 `1` 切回选择模式。
3. 沿 `Proc 0` 轨道观察 worker 依次执行的区段。用 `.sched` 文件看队列长度，用时间线看执行区间。要单独查看创建循环，可以返回首页，打开 **User-defined regions** 并找到 `enqueue burst`。看完后在终端按 `Ctrl+C` 退出。

继续阅读[实验 4：溢出到全局可运行队列](../006-global-runnable-queue/006-global-runnable-queue.zh-CN.md)。
