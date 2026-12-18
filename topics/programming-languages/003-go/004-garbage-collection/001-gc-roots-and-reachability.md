# GC Roots and Reachability in Go

[简体中文](001-gc-roots-and-reachability.zh-CN.md) · [Previous topic: Escape analysis](../003-memory-allocation/001-escape-analysis/001-escape-analysis.md)

Escape analysis helps the compiler decide where to allocate a value. Once a value is on the heap, the garbage collector needs to decide whether the program can still reach it. Go answers that question by following pointers. [Go GC guide](https://go.dev/doc/gc-guide#tracing-garbage-collection)

## Start from the roots

A **GC root** is a starting point for tracing references. In Go, common roots include live pointers on goroutine stacks and pointers stored in package-level variables. The collector also scans references held by the runtime. Starting from these roots, it follows pointers to heap objects, then follows pointers inside those objects. An object is **reachable** if any path from a root leads to it. Go’s collector keeps reachable objects alive and can reclaim unreachable heap objects. [Go GC guide on tracing](https://go.dev/doc/gc-guide#tracing-garbage-collection)

A **package-level pointer** is a global variable with a pointer type. For example, `var root *Node` declared outside any function is a global the collector can trace through when it points to an object. A global such as `var count int` holds a number and contributes no pointer to trace.

Some references are carried by values such as slices and strings. A live slice can keep its backing array reachable even when the slice is the only way the program can access that array. [Go GC guide on objects and pointers](https://go.dev/doc/gc-guide#tracing-garbage-collection)

## Follow the pointers

Each arrow below points from a reference to its target. `A` through `D` are heap objects.

```mermaid
flowchart LR
    subgraph Roots["GC roots"]
        Stack["Live stack pointer"]
        Global["Global pointer"]
    end
    subgraph Heap["Heap objects"]
        A["A"] --> B["B"]
        C["C"] --> D["D"]
        D --> C
    end
    Stack --> A
    Global --> B
```

- **`A` and `B` are reachable.** The stack root leads to `A` and then to `B`. The package-level pointer gives `B` a second path.
- **`C` and `D` are unreachable.** Their pointers form a cycle with no path into it from the roots. Both objects are eligible for collection.

If the package-level pointer is set to `nil`, `B` remains reachable through `A`. Once the stack pointer also stops being live, `A` and `B` become unreachable in this graph. The collector can reclaim their storage during garbage collection.

This graph is the input to **tri-color marking**. The next article will show how the collector keeps track of which objects it has discovered and which ones it still needs to scan.
