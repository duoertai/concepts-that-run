# Lab 3: The Local Runnable Queue

[简体中文](005-local-runnable-queue.zh-CN.md) · [Lab 2: `GOMAXPROCS` and parallel execution](../004-gomaxprocs-trace/004-gomaxprocs-trace.md) · [GMP source reading](../002-gmp-source-reading.md)

One producer launches 64 CPU-bound goroutines with `GOMAXPROCS=1`. The burst builds a backlog on the sole P. Scheduler snapshots show how many goroutines are queued. The execution trace shows when they run. [Standalone Go file](005-local-runnable-queue.go)

## Build and run

Run the compiled binary with `GODEBUG=schedtrace=10` to sample the lab process roughly every 10 ms. Run these commands from the lab directory in the same shell. [Scheduler diagnostics](https://go.dev/src/runtime/extern.go)

```sh
lab_dir=$(mktemp -d)
go build -o "$lab_dir/local-queue" 005-local-runnable-queue.go
GOMAXPROCS=1 GODEBUG=schedtrace=10 "$lab_dir/local-queue" \
  -trace "$lab_dir/local-queue.out" 2>"$lab_dir/local-queue.sched"
head "$lab_dir/local-queue.sched"
```

## Read the queue depth

In a `SCHED` line, `runqueue=` gives the global queue size. The first bracketed list after it gives the local queue sizes in P order. With one P, that list has a single number for `Proc 0`. The local count excludes the separate `runnext` slot. [Snapshot implementation](https://go.dev/src/runtime/proc.go#L6950)

One run showed `runqueue=0 [ 55 ]` at 14 ms and `runqueue=0 [ 2 ]` at 99 ms. The global queue was empty in both samples while P0’s local backlog shrank from 55 to 2. The exact numbers depend on when the runtime samples the queue. If the workers finish before you capture a useful sample, increase `-iterations`.

## Find the workers in the browser

```sh
go tool trace "$lab_dir/local-queue.out"
```

Keep the command running. If the viewer does not open automatically, paste the localhost URL from the terminal into Chrome or Chromium.

1. On the landing page, click **View trace by proc** under **Event timelines for running goroutines**.
2. Below **STATS**, find **PROCS** and the `Proc 0` lane. Click a colored `G<id> main.queueWorker` bar to see its duration. Press `3` and drag upward on the timeline to zoom in, then press `1` to return to selection mode.
3. Follow successive worker bars along `Proc 0`. Use the `.sched` file for queue depths and the timeline for execution intervals. To find the creation loop separately, return to the landing page, open **User-defined regions**, and look for `enqueue burst`. Press `Ctrl+C` in the terminal when you’re done.

Continue with [Lab 4: Overflow into the global runnable queue](../006-global-runnable-queue/006-global-runnable-queue.md).
