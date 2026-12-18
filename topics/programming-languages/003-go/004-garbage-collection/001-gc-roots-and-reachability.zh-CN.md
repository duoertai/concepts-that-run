# Go 的 GC 根与可达性

[English](001-gc-roots-and-reachability.md) · [前一主题：逃逸分析](../003-memory-allocation/001-escape-analysis/001-escape-analysis.zh-CN.md)

逃逸分析帮助编译器决定把值分配在哪里。值分配到堆上之后，垃圾回收器需要判断程序是否还能访问它。Go 通过追踪指针来判断。[Go GC 指南](https://go.dev/doc/gc-guide#tracing-garbage-collection)

## 从根出发

**GC 根**是追踪引用的起点。在 Go 中，常见的根包括 goroutine 栈上仍然活跃的指针，以及包级变量中的指针。回收器也会扫描运行时持有的引用。它从这些根出发，沿指针访问堆对象，再继续追踪对象内部的指针。只要存在一条从根通往某个对象的路径，这个对象就是**可达的**。Go 的回收器会保留可达对象，并可以回收不可达的堆对象。[Go GC 指南：追踪式垃圾回收](https://go.dev/doc/gc-guide#tracing-garbage-collection)

**包级指针**是指针类型的全局变量。例如，在所有函数之外声明的 `var root *Node` 就是一个全局变量。它指向对象时，回收器可以沿这个指针找到该对象。`var count int` 这样的全局变量存的是数值，因此没有指针可供追踪。

切片和字符串之类的值也包含引用。只要切片还活跃，即使程序只能通过这个切片访问底层数组，该数组也仍然可达。[Go GC 指南：对象与指针](https://go.dev/doc/gc-guide#tracing-garbage-collection)

## 沿指针追踪

下图中的箭头从引用指向它的目标。`A` 到 `D` 都是堆对象。

```mermaid
flowchart LR
    subgraph Roots["GC 根"]
        Stack["活跃的栈上指针"]
        Global["全局指针"]
    end
    subgraph Heap["堆对象"]
        A["A"] --> B["B"]
        C["C"] --> D["D"]
        D --> C
    end
    Stack --> A
    Global --> B
```

- **`A` 和 `B` 可达。** 栈上的根先指向 `A`，再由 `A` 指向 `B`。包级指针为 `B` 提供了第二条路径。
- **`C` 和 `D` 不可达。** 它们的指针形成了一个环。从根出发的追踪无法到达其中任何一个对象，因此两者都可以被回收。

把包级指针设为 `nil` 后，`B` 仍然可以通过 `A` 到达。等到栈上的指针也不再活跃时，这张图中的 `A` 和 `B` 就变成了不可达对象。垃圾回收器可以在回收过程中重新利用它们占用的存储空间。

这张对象图是**三色标记**的输入。下一篇会说明回收器如何记录哪些对象已经被发现，以及哪些对象还需要扫描。
