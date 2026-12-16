# Go 的设计与运行时权衡

[English](go-overview.md) · [Go 环境配置](../setup.md)

Go 将静态类型和原生编译与运行时结合起来。运行时负责调度 goroutine 和管理堆内存。我们可以沿用[编程语言比较](../../001-language-comparison/comparing-programming-languages.zh-CN.md)中的六个维度来理解这些设计选择。

## 语言设计

Go 采用静态类型。类型通过自己的方法集满足接口，因此调用方可以定义一个小接口，并使用已经满足该接口的类型。类型参数让同一份实现可以处理多种类型，编译器负责检查类型约束。API 通常把可恢复的错误作为值返回，由调用方决定如何处理或继续向上传递。
[Go 语言规范](https://go.dev/ref/spec)

## 执行模型

面向原生目标时，Go 的标准工具链提前为目标操作系统和 CPU 架构编译代码。生成的可执行文件包含 Go 运行时。操作系统启动进程后，内核调度线程，Go 运行时则把 goroutine 调度到这些线程上。
[Go 编译器](https://pkg.go.dev/cmd/compile) · [操作系统概述](../../002-operating-system-overview/operating-system-overview.zh-CN.md)

## 资源管理

编译器通过逃逸分析判断哪些分配可以留在栈上。垃圾回收器回收不可达的堆对象。分配速率和堆中存活对象的总大小会影响垃圾回收消耗的 CPU 时间和内存。文件和套接字等资源的生命周期仍由程序负责，可以显式关闭，也可以通过延迟清理关闭。
[Go 垃圾回收指南](https://go.dev/doc/gc-guide)

## 并发模型

运行时可以把多个 goroutine 调度到不同的操作系统线程上。任务可以通过通道通信来协调，也可以用互斥锁等同步机制保护共享状态。当一个 goroutine 等待通道操作时，运行时可以挂起它并调度其他任务。

调度器用 **G** 表示 goroutine，用 **M** 表示操作系统线程，用 **P** 表示 M 执行 Go 代码所需的运行时资源。`GOMAXPROCS` 决定 P 的数量，从而限制能同时执行 Go 代码的线程数。进程可以拥有额外的操作系统线程，例如阻塞在系统调用中的线程。
[Go 运行时调度说明](https://go.dev/src/runtime/HACKING#hdr-Scheduler_structures)

## 工程特性

Go 的工具可以从不同角度观察同一个程序。CPU 剖析能显示执行采样集中在哪里。执行跟踪能显示 goroutine 何时运行、何时等待。竞态检测器可以发现实际执行路径上的数据竞争。这些观测结果取决于工作负载和运行环境。
[Go 诊断工具](https://go.dev/doc/diagnostics) · [竞态检测器](https://go.dev/doc/articles/race_detector)

## 生态系统与部署

标准工具链涵盖依赖管理、格式化、构建和测试。标准库提供网络、密码学和 HTTP 等功能。Go 代码可以通过 cgo 调用 C 库，相应的构建或部署可能需要额外的原生编译器或库。
[Go 模块参考](https://go.dev/ref/mod) · [标准库](https://pkg.go.dev/std) · [cgo 文档](https://pkg.go.dev/cmd/cgo)
