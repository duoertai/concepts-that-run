# Lab 2: `GOMAXPROCS` and Parallel Execution

[简体中文](004-gomaxprocs-trace.zh-CN.md) · [Lab 1: Goroutine lifecycle](../003-goroutine-lifecycle-trace/003-goroutine-lifecycle-trace.md) · [GMP source reading](../002-gmp-source-reading.md)

Run the same two CPU-bound goroutines with one P and with two Ps. Each worker waits for a shared start signal, runs the same fixed number of iterations, and returns a checksum. `-procs` sets `GOMAXPROCS`, the number of Ps available to run Go code. The workload stays the same across both runs. [Go runtime documentation](https://pkg.go.dev/runtime#GOMAXPROCS)

## Record two traces

Run the [standalone Go file](004-gomaxprocs-trace.go) from this directory.

```sh
go run 004-gomaxprocs-trace.go -procs 1 -trace procs-1.out
go run 004-gomaxprocs-trace.go -procs 2 -trace procs-2.out
```

The output should show `workers=2` and the same two checksums in both runs. Use a machine with at least two logical CPUs available to the process for the comparison. If the spans are too short to inspect, increase `-iterations` by the same amount in both commands.

## Find the workers in the browser

```sh
go tool trace procs-1.out
```

Keep the command running. If a tab doesn’t open automatically, open the localhost URL printed in your terminal in Chrome or Chromium.

1. On the landing page, under **Event timelines for running goroutines**, click **View trace by proc**.
2. Below **STATS**, find **PROCS** and the `Proc 0` lane. The horizontal ruler shows elapsed trace time. Each `Proc` lane represents one Go scheduler P. The two-P run adds `Proc 1`.
3. Click a long colored bar labeled `G<id> main.cpuWorker`. Check its name and duration in the details pane. If the bars are crowded, press `3`, then drag upward on the timeline to zoom in. Press `1` to return to selection mode. To look up the two worker IDs, return to the landing page and open **Goroutine analysis → `main.cpuWorker`**. The IDs in that table match the `G<id>` labels for that run.
4. Open `procs-2.out` with `go tool trace procs-2.out` in a second terminal and repeat the steps. Press `Ctrl+C` in each terminal when you are done.

[Go trace viewer walkthrough](https://go.dev/blog/flight-recorder)

## Compare the execution spans

| Run | What to look for in **View trace by proc** |
| --- | --- |
| `-procs 1` | Both workers' spans appear on `Proc 0`. At any instant, at most one of the two workers has a running span. |
| `-procs 2` | Look for a span from one worker on `Proc 0` and a span from the other on `Proc 1` that cover the same horizontal time interval. |

A worker can have several spans during one run. Use the `G<id>` labels to track it even if it resumes on a different P. Overlap on two P lanes shows that the Go runtime recorded both workers in the running state during that interval. The OS schedules the underlying threads separately. [Go trace viewer lane definitions](https://go.dev/src/internal/trace/traceviewer/http.go)

In one comparison on `darwin/arm64` with Go 1.27.5, the one-P trace showed zero overlap and the two-P trace contained a pair of worker spans that overlapped for about 25 ms.

Continue with [Lab 3: The local runnable queue](../005-local-runnable-queue/005-local-runnable-queue.md).
