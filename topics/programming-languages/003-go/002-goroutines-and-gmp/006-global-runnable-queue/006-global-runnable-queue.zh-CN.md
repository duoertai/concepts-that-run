# 实验 4：溢出到全局可运行队列

[English](006-global-runnable-queue.md) · [实验 3：本地可运行队列](../005-local-runnable-queue/005-local-runnable-queue.zh-CN.md) · [GMP 源码阅读](../002-gmp-source-reading.zh-CN.md)

保留实验 3 的 `GOMAXPROCS=1` 和每个 goroutine 的 CPU 工作量，将一批启动的 worker 从 64 个增加到 768 个，让生产者有机会填满 P0 的本地队列。观察工作如何溢出到全局队列，再从全局队列补充到本地队列。[独立 Go 文件](006-global-runnable-queue.go)

## 构建并运行

在本目录下构建并运行二进制程序，采集调度器快照。后面的查看器命令也在同一个 shell 中运行。

```sh
lab_dir=$(mktemp -d)
go build -o "$lab_dir/global-queue" 006-global-runnable-queue.go
GOMAXPROCS=1 GODEBUG=schedtrace=10 "$lab_dir/global-queue" \
  -trace "$lab_dir/global-queue.out" 2>"$lab_dir/global-queue.sched"
less "$lab_dir/global-queue.sched"
```

## 观察溢出和补充

`runqueue=` 是全局队列长度，紧跟其后的方括号内是 P0 的本地队列长度。下面是一次 Go 1.27.5 运行中的部分采样，省略了无关字段。

```text
 15 ms  runqueue=516 [ 248 ]
346 ms  runqueue=512 [  15 ]
368 ms  runqueue=384 [ 126 ]
896 ms  runqueue=  0 [ 117 ]
```

1. **溢出。** 当入队操作发现本地队列的 256 个槽位已满时，`runqputslow` 会从本地队列取出 128 项，连同当前待入队的一项一起转入全局队列。早期采样中的 516 和四批各 129 项的结果一致。快照记录的是采样时刻的队列长度。[本地队列定义](https://go.dev/src/runtime/runtime2.go#L807) · [溢出路径](https://go.dev/src/runtime/proc.go#L7575)
2. **补充。** 从 346 毫秒到 368 毫秒这两次采样之间，全局队列减少了 128 项，本地队列则变长了。调度器批量从全局队列取工作时，可以选一个 goroutine 立即运行，再把其余 goroutine 放入本地队列。[调度选择](https://go.dev/src/runtime/proc.go#L3491) · [从全局队列批量取工作](https://go.dev/src/runtime/proc.go#L7344)

采样时间和计数每次都可能不同。把早期积压和全局队列长度的明显下降与实验 3 的小批量结果进行对照。

## 在浏览器里找到 worker

```sh
go tool trace "$lab_dir/global-queue.out"
```

如果浏览器没有自动打开，把终端打印的本机地址粘贴到 Chrome 或 Chromium 中。

1. 在首页的 **Event timelines for running goroutines** 下，点击 **View trace by proc**。
2. 找到 **PROCS → Proc 0**。按 `3` 向上拖动放大，再按 `1` 点击 `G<id> main.queueWorker` 色块。包括从全局队列取出的工作在内，所有 worker 都在唯一的 P 上执行。
3. 用 `.sched` 文件查看队列长度，用时间线查看执行区间。要找到生产者的创建循环，可以返回首页，在 **User-defined regions** 下查找 `enqueue burst`。看完后在终端按 `Ctrl+C` 退出。

继续阅读[实验 5：P 之间的工作窃取](../007-work-stealing/007-work-stealing.zh-CN.md)。
