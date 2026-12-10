# What Do We Compare When We Compare Programming Languages?

[简体中文](comparing-programming-languages.zh-CN.md)

Programming languages are often compared by syntax or isolated performance
numbers. For systems engineering, a more useful question is how a language
helps us express programs and use computing resources correctly and
efficiently.

This article introduces the components involved and the questions we will use
in later comparisons.

## Where a program runs

```text
Source code
    ↓
Compiler / interpreter / runtime
    ↓
Operating system
    ↓
CPU · Memory · Storage · Network
```

- **CPU** executes instructions and performs computation.
- **Memory** holds the program's active data. Access patterns and data layout
  can matter as much as the number of calculations.
- **Storage and network** retain or exchange data, but are generally much
  slower than CPU and memory operations.
- **Operating system** manages these resources through processes, threads,
  virtual memory, files, and network sockets.
- **Compiler or runtime** translates language features into operations that
  the operating system and hardware can execute.

Using resources efficiently usually means:

- Performing less unnecessary computation
- Moving less data
- Keeping frequently used data close to the CPU
- Avoiding unnecessary allocation and copying
- Using concurrency without creating excessive contention
- Avoiding unnecessary waits on storage, networks, and other I/O

Programming languages differ partly in how they expose, manage, or hide these
resources. Some give programmers more direct control; others delegate more
work to the compiler or runtime.

## What we compare

When we compare programming languages, we will look at several related areas:

- **Language design:** types, data models, error handling, and abstraction
- **Execution model:** native compilation, virtual machines, interpretation,
  and just-in-time compilation
- **Resource management:** memory allocation, garbage collection, ownership,
  and resource lifetime
- **Concurrency:** threads, asynchronous execution, message passing, and
  shared state
- **Engineering characteristics:** correctness, performance, predictability,
  observability, and maintainability
- **Ecosystem:** libraries, tooling, interoperability, deployment, and
  community support

A language cannot be evaluated independently of its implementation, workload,
and operating environment. There is no universally best language—only
different tradeoffs for different problems.

This framework will guide the focused implementations and experiments in the
rest of the series.
