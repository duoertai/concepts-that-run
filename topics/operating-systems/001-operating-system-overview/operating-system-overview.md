# What Does the Operating System Do for Your Program?

[简体中文](operating-system-overview.zh-CN.md) · [Previous topic](../../programming-languages/001-language-comparison/comparing-programming-languages.md)

## How code runs

A **process** holds resources such as an address space and open files. A
**thread** executes code within that process. Threads share the process's
address space, and each has its own stack and CPU register state.

The **kernel** is the privileged core of the operating system. Its scheduler
assigns runnable threads to CPU cores. In a **context switch** between threads,
the kernel saves one thread's execution state and restores another's.

Application code normally runs in user mode. During a **system call**, the
calling thread enters kernel mode to request an operation. If the operation
blocks, the calling thread waits and the scheduler can run another thread.

### Examples on Linux

- For file I/O, `openat` opens a file, `read` and `write` transfer bytes, and
  `close` releases a file descriptor.
- For virtual memory, `mmap` maps a range of virtual addresses and `munmap`
  removes a mapping.
- For networking, `socket` creates a communication endpoint and `connect`
  connects it to a peer.
- For execution, `clone` creates a process or thread depending on its flags,
  and `execve` replaces the program running in the current process.

## How programs access resources

- With **virtual memory**, the kernel manages mappings in pages. Reserving
  address space and touching those pages can have different costs. Resident
  memory measures how much of a process's mappings is in physical memory.
- On Unix-like systems, programs access **files and sockets** through file
  descriptors. A file read can draw from a library buffer, the kernel's page
  cache, or storage. A buffered write can return before the data is durable.
  With asynchronous I/O, a runtime can run other tasks while a request is
  pending. Increasing concurrency can also increase contention.
- **Isolation and limits** determine what a process can use. Address spaces
  and permissions control access. Limits can cap CPU time, memory, or open
  files even when the machine has spare capacity.

## How to find the bottleneck

For a slow operation, distinguish time spent running on a CPU, ready to run
but waiting for a CPU, and blocked on I/O or synchronization. CPU time and
scheduler data help explain execution delays. Resident memory and page faults
help explain memory costs. System call counts and I/O latency help explain data
access costs.

For example, read the same cached file with two different chunk sizes and
library buffering disabled. Keep cache conditions fixed and compare the read
system call count and elapsed time. Larger chunks can deliver the same bytes
with fewer calls.
