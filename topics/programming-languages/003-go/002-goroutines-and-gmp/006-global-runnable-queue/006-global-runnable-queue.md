# Lab 4: Overflow into the Global Runnable Queue

[简体中文](006-global-runnable-queue.zh-CN.md) · [Lab 3: The local runnable queue](../005-local-runnable-queue/005-local-runnable-queue.md) · [GMP source reading](../002-gmp-source-reading.md)

Keep `GOMAXPROCS=1` and the same CPU work per goroutine as in Lab 3. Increase the burst from 64 to 768 workers so the producer can fill P0’s local queue. Observe the spill into the global queue and the subsequent refill of the local queue. [Standalone Go file](006-global-runnable-queue.go)

## Build and run

From this directory, build the lab and capture scheduler snapshots from the binary. Keep the same shell for the viewer command below.

```sh
lab_dir=$(mktemp -d)
go build -o "$lab_dir/global-queue" 006-global-runnable-queue.go
GOMAXPROCS=1 GODEBUG=schedtrace=10 "$lab_dir/global-queue" \
  -trace "$lab_dir/global-queue.out" 2>"$lab_dir/global-queue.sched"
less "$lab_dir/global-queue.sched"
```

## Read the spill and refill

Read `runqueue=` as the global depth and the number in the brackets immediately after it as P0’s local depth. These are selected snapshots from one Go 1.27.5 run, with unrelated fields omitted.

```text
 15 ms  runqueue=516 [ 248 ]
346 ms  runqueue=512 [  15 ]
368 ms  runqueue=384 [ 126 ]
896 ms  runqueue=  0 [ 117 ]
```

1. **Spill.** When an enqueue finds the 256-entry local queue full, `runqputslow` moves 128 entries from that queue plus the entry being enqueued to the global queue. The early sample of 516 is consistent with four batches of 129. Snapshots record queue depths at sample times. [Local queue definition](https://go.dev/src/runtime/runtime2.go#L807) · [Overflow path](https://go.dev/src/runtime/proc.go#L7575)
2. **Refill.** Between the 346 ms and 368 ms snapshots, the global count fell by 128 while the local count rose. This is the pattern to look for when the scheduler takes a batch from the global queue. It selects one goroutine to run and can add the rest to the local queue. [Scheduler selection](https://go.dev/src/runtime/proc.go#L3491) · [Global queue batch retrieval](https://go.dev/src/runtime/proc.go#L7344)

Sampling times and counts vary between runs. Compare the early backlog and the larger downward steps in global depth with the small-burst run from Lab 3.

## Find the workers in the browser

```sh
go tool trace "$lab_dir/global-queue.out"
```

If the browser does not open automatically, open the localhost URL printed in the terminal in Chrome or Chromium.

1. On the landing page, under **Event timelines for running goroutines**, click **View trace by proc**.
2. Find **PROCS → Proc 0**. Zoom with `3` and an upward drag, then press `1` and click a `G<id> main.queueWorker` bar. The workers execute on the one P, including the work drawn from the global queue.
3. Use the `.sched` file for queue depths and the timeline for execution intervals. To find the producer’s creation loop, return to the landing page and look for `enqueue burst` under **User-defined regions**. Press `Ctrl+C` in the terminal when you’re done.

Continue with [Lab 5: Work stealing between Ps](../007-work-stealing/007-work-stealing.md).
