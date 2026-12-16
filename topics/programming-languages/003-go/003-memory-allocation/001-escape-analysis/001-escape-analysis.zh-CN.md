# 实验 1：Go 的值存在哪里？

[English](001-escape-analysis.md) · [Go 环境配置](../../setup.md)

goroutine 的**栈**为它正在执行的函数调用提供存储空间。函数返回或循环进入下一轮后，栈上的槽位可以被复用。只要还能通过引用访问一个**堆**上的对象，它就可以继续存活，包括在创建它的函数返回之后。[Go FAQ：栈分配与堆分配](https://go.dev/doc/faq#stack_or_heap)

## 逃逸分析是怎么工作的

**逃逸分析**发生在编译时。Go 编译器会追踪指针如何经过赋值、函数参数和返回值。遇到直接调用时，编译器可以利用被调用函数的分析摘要，判断它会返回某个参数、把它保存到生命周期更长的地方，还是只通过指针读取数值。[Go 编译器逃逸分析源码](https://go.dev/src/cmd/compile/internal/escape/escape.go#L21)

编译器要判断的是，栈上的槽位可以复用之后，原来的值是否还可能被引用。只通过指针读取数值的辅助函数可以接收调用者栈上值的地址。包级变量则可以在当前调用或循环迭代结束后继续持有这个地址，所以把地址存进去会让指针所指向的值逃逸到堆上。把地址保存到已有的堆对象中，也会使这个值逃逸。

辅助函数返回 `&x` 时，调用者会得到 `x` 的地址。如果编译器内联了这个函数，就可以直接分析调用者如何使用该地址。如果使用范围始终局限在调用者内部，编译器可能会把 `x` 放在调用者的栈帧中。分配位置取决于编译后的代码可能会使用这个引用多久。[Go 编译器优化流程](https://go.dev/src/cmd/compile/README) · [Go FAQ：变量的分配与生命周期](https://go.dev/doc/faq#stack_or_heap)

## 对比 `&value` 的两种用法

两个基准测试都创建一个 `uint64`，再把它的地址传给 `readValue`，由该函数返回读到的数值。`//go:noinline` 让编译后的代码保留这次函数调用。在 `BenchmarkLocalPointer` 中，指针只在调用期间使用。`BenchmarkEscapingPointer` 还把地址保存到包级变量中，因此这一轮循环结束后，仍然可以通过该变量访问这个值。[基准测试源码](001-escape-analysis_test.go)

## 查看编译器的判断

在本实验目录中执行命令。基准测试使用了 Go 1.24 起提供的 `testing.B.Loop`。[Go 基准测试 API](https://pkg.go.dev/testing#B.Loop)

```sh
go test -run '^$' -gcflags=-m=2 001-escape-analysis_test.go 2>&1 \
  | grep '001-escape-analysis_test.go:'
```

在输出中寻找以下信息。[Go 编译器的逃逸分析诊断](https://go.dev/doc/gc-guide#Escape_analysis)

- `p does not escape` 指的是 `readValue` 的参数。该函数通过指针读取数值，然后返回这个数值。
- `moved to heap: value` 指的是 `BenchmarkEscapingPointer` 中的 `value`。前面的诊断信息展示了它的地址如何流入 `retainedPointer`。在这个实验里，这条信息表示编译器安排 `value` 从一开始就分配在堆上。

## 测量堆分配

```sh
go test -run '^$' -bench . -benchmem 001-escape-analysis_test.go
```

在 `darwin/arm64` 上使用 Go 1.27.5 运行三次，分配数据一致。

| 基准测试 | B/op | allocs/op |
| --- | ---: | ---: |
| `BenchmarkLocalPointer` | 0 | 0 |
| `BenchmarkEscapingPointer` | 8 | 1 |

`B/op` 是每次操作分配的堆字节数，`allocs/op` 是每次操作的堆分配次数。局部使用指针的案例可以传递栈上值的地址。发生逃逸的案例每轮分配一个 `uint64`，并把它的地址保存在包级变量中。这两项指标衡量堆分配，编译器的诊断信息则指出了引发分配的值。[Go 基准测试分配指标](https://pkg.go.dev/testing#BenchmarkResult.AllocsPerOp)
