# 实验 7：异步抢占

[English](009-asynchronous-preemption.md) · [实验 6：阻塞系统调用与 P 的移交](../008-blocking-syscall-handoff/008-blocking-syscall-handoff.zh-CN.md) · [GMP 源码阅读](../002-gmp-source-reading.zh-CN.md#在基础路径之后阅读抢占)

**异步抢占**让 Go 可以在能够安全保存状态的位置中断正在运行的 goroutine。调度器随后可以在同一个 P 上执行另一个 goroutine，再恢复被中断的 goroutine。这个中断可以发生在普通 CPU 循环的执行途中。[Go 运行时抢占](https://go.dev/src/runtime/preempt.go#L5)

在 `GOMAXPROCS=1` 的条件下，CPU worker 先创建一个短小的探测 goroutine，再进入一个没有函数调用、迭代次数固定的循环。测量探测 goroutine 从进入可运行状态到获得唯一的 P 等了多久。校验值用于确认两次运行完成了相同的计算。[独立 Go 文件](009-asynchronous-preemption.go)

## 记录两份追踪

在实验目录中构建一次，运行同一个二进制文件两次。`asyncpreemptoff=1` 会禁用基于信号的异步抢占。两次运行都保留同步安全点。[Go 运行时诊断参数](https://go.dev/src/runtime/extern.go#L227)

```sh
lab_dir=$(mktemp -d)
go build -o "$lab_dir/preemption" 009-asynchronous-preemption.go
GODEBUG=asyncpreemptoff=0 "$lab_dir/preemption" -trace "$lab_dir/async-on.out"
GODEBUG=asyncpreemptoff=1 "$lab_dir/preemption" -trace "$lab_dir/async-off.out"
```

两次运行的校验值应相同。如果在启用异步抢占的运行中，CPU worker 在被抢占前就执行完了循环，可以在**两条**命令中设置同一个更大的 `-iterations`。

## 在浏览器里找到暂停的位置

```sh
go tool trace "$lab_dir/async-on.out"
```

查看期间保持命令运行。如果浏览器没有自动打开，把终端打印的本机地址粘贴到 Chrome 或 Chromium 中。

1. 在首页选择 **View trace by proc**。在 **STATS** 下方找到 **PROCS → Proc 0**，再找到第一个 `G<id> main.cpuWorker` 执行区段。启用异步抢占时，CPU worker 可以暂停，让探测 goroutine 在同一个 P 上先运行，再恢复计算。
2. 在第一个区段的末尾附近按 `3` 并向上拖动以放大，再按 `1` 选择区段。探测 goroutine 的区段很短。要查两个 ID，可以回到首页打开 **Goroutine analysis**，再选择 `main.cpuWorker` 或 `main.latencyProbe`。
3. 在终端按 `Ctrl+C`，再运行 `go tool trace "$lab_dir/async-off.out"`。比较 CPU worker 第一个区段的长度以及探测 goroutine 出现的位置。在这份追踪里重新查找 ID。看完后按 `Ctrl+C` 退出。

## 测量探测 goroutine 的等待时间

读取探测 goroutine 的 `NotExist->Runnable` 和第一条 `Runnable->Running` 事件。将 `9` 换成当前追踪中的探测 goroutine ID。第二次运行使用 `async-off.out`。[Go 追踪工具文档](https://go.dev/src/cmd/trace/doc.go)

```sh
go tool trace -d=parsed "$lab_dir/async-on.out" \
  | grep -E 'GoID=9 (NotExist->Runnable|Runnable->Running)'
```

用第二条事件的 `Time` 减去第一条的 `Time`，再除以 `1,000,000` 得到毫秒数。在 macOS 上使用 Go 1.27.5 的一次对比中，启用异步抢占时等待了 **13.49 毫秒**，禁用时等待了 **136.74 毫秒**。

## 确认 CPU worker 通过哪条路径被抢占

查看原因是 `Reason="preempted"` 的 `Running->Runnable` 事件下方的调用栈。把 `8` 换成 CPU worker 的 ID，再用另一份追踪和对应的 worker ID 运行同一条命令。

```sh
go tool trace -d=parsed "$lab_dir/async-on.out" \
  | grep -A 10 'GoID=8 Running->Runnable Reason="preempted"'
```

- **启用时。** 状态转换的调用栈包含 `runtime.asyncPreempt` 和循环内的栈帧。运行时在异步安全点中断了 CPU worker，随后探测 goroutine 在 P0 上运行。
- **禁用时。** 循环可以一直执行到结束，探测 goroutine 才获得 P0。在测试中，追踪记录了 `preempted`，调用栈中有 `runtime/trace.(*Region).End`。这个调用位于循环之后，提供了一个同步抢占点。结合状态转换的调用栈和原因字段，可以区分这两条路径。[Go 运行时抢占路径](https://go.dev/src/runtime/preempt.go)
