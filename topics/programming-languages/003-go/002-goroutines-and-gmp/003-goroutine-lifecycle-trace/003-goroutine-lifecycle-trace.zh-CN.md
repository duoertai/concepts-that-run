# 使用运行时追踪观察 Goroutine 生命周期

[English](003-goroutine-lifecycle-trace.md) · [GMP 源码阅读](../002-gmp-source-reading.zh-CN.md) · [Goroutine 与 G–M–P](../001-goroutines-and-gmp.zh-CN.md)

这个第一个实验使用 Go 运行时执行追踪观察一个 goroutine 的生命周期。
程序不会打印自己猜测的“等待中”或“运行中”状态，而是记录追踪、解码运行时的
`StateTransition` 事件，并打印真实的 `GoID`、`M`、`P`、状态转换、时间戳和原因。

## 实验内容

worker 在一个通道上等待一段时间，让运行时记录真实的阻塞区间。通道只是用来产生运行时转换，
不是状态标签。

```mermaid
flowchart LR
    C["创建 worker G"] --> R["运行时报告 Runnable"]
    R --> X["运行时报告 Running"]
    X --> W["运行时报告 Waiting<br/>原因：chan receive"]
    W --> U["运行时报告 Runnable"]
    U --> X2["运行时报告 Running"]
    X2 --> D["运行时报告 NotExist"]
```

完整程序是 [`003-goroutine-lifecycle-trace.go`](003-goroutine-lifecycle-trace.go)。
程序唯一的追踪标记用于让解码器找到正确的 `GoID`，状态值本身来自运行时。

## 运行程序

使用本系列采用的 Go 1.27.5 工具链：

```text
go run 003-goroutine-lifecycle-trace.go -trace lifecycle.out -procs 1 -wait 100ms
```

程序会调用 `go tool trace -d=parsed`，并打印类似这样的摘要：

```text
worker GoID=<运行时 id>
delta_us  M           P  transition                 reason
     0.0  <M>         0  NotExist -> Runnable
     1.0  <M>         0  Runnable -> Running
     2.5  <M>         0  Running -> Waiting        chan receive
 10000.0  <M>         0  Waiting -> Runnable
 10001.0  <M>         0  Runnable -> Running
 10600.0  <M>         0  Running -> NotExist
```

标识符和时间由运行时分配，每次运行都可能不同。状态名称和等待原因不是程序自己生成的。

使用 `-analyze=false` 可以只生成追踪文件，省略终端摘要。

## 打开浏览器查看器

在实验目录中打开上一步生成的 `lifecycle.out`：

```text
go tool trace lifecycle.out
```

查看期间保持命令运行。如果浏览器没有自动打开，把终端打印的本机地址复制到 Chrome 或 Chromium 中。
看完后在终端按 `Ctrl+C` 退出。

1. 打开 **Goroutine analysis**，选择 `main.main.func1`，再点击与终端输出中
   `worker GoID` 一致的 goroutine ID。
2. 在 worker 的时间线上，放大较长空档的起点和终点，点击两侧短暂的执行区段。
   在本实验中，这段空档的大部分时间都在等待通道接收。要计算阻塞时长，用
   `Waiting → Runnable` 的 `delta_us` 减去 `Running → Waiting` 的 `delta_us`。
   从 `Waiting → Runnable` 到下一次 `Runnable → Running` 的时间是调度等待时间。
3. 返回首页，打开 **View trace by proc**，查看 worker 在哪个 P 上运行。使用 `-procs 1` 时，
   两段执行都在 `Proc 0` 上。打开 **View trace by thread**，可以查看每段执行对应的操作系统线程（M）。

## 阅读输出字段

每个解码后的状态转换包含多个身份信息：

| 字段 | 含义 |
| --- | --- |
| `GoID` | 状态发生变化的 goroutine。 |
| `M` | 发出事件的操作系统线程上下文。 |
| `P` | 与事件关联的处理器上下文。 |
| `G` | 运行时发出事件时正在执行的 goroutine。 |
| `Reason` | 状态变化的原因，例如 `chan receive` 或 `preempted`。 |

`G` 和 `GoID` 不能混用。调度器改变状态时可能没有用户 goroutine 正在执行，因此事件中的 `G` 可能是 `-1`。
同样，没有普通执行上下文的事件中，`M` 或 `P` 也可能是 `-1`。

## 把追踪对应到运行时源码

| 观察到的转换 | 要阅读的源码路径 | 含义 |
| --- | --- | --- |
| `NotExist → Runnable` | `newproc1` | 运行时创建或复用 G。 |
| `Runnable → Running` | `schedule` → `findRunnable` → `execute` | 持有 P 的 M 选中 G。 |
| `Running → Waiting`，原因是 `chan receive` | 通道等待 → `gopark` | G 在通道上挂起。 |
| `Waiting → Runnable` | 通道唤醒 → `ready`/`goready` | G 再次具备运行资格。 |
| `Running → NotExist` | `goexit0` | worker 退出。 |

源码阅读文章详细解释这些函数。这个实验则用运行时证据验证解释，而不是在应用日志中重新制造这些状态。

## 查看原始事件

程序解析的文本来自：

```text
go tool trace -d=parsed lifecycle.out
```

解码格式属于内部工具格式，因此与 Go 版本绑定。比较追踪时应该固定工具链版本。
标准查看器仍然适合探索摘要程序没有打印的事件。

如需周期性调度器快照，可以运行：

```text
GODEBUG=schedtrace=1000,scheddetail=1 go run 003-goroutine-lifecycle-trace.go -trace lifecycle.out -wait 500ms
```

快照和执行追踪回答的问题不同。追踪展示随时间变化的状态转换，调度器快照则按时间间隔总结处理器、线程和队列。

实验依赖 [`runtime/trace`](https://pkg.go.dev/runtime/trace) 和 [`go tool trace`](https://go.dev/src/cmd/trace/doc.go)。
每次保存追踪时都应该记录 Go 版本。

下一篇：[实验 2：`GOMAXPROCS` 与并行执行](../004-gomaxprocs-trace/004-gomaxprocs-trace.zh-CN.md)。
