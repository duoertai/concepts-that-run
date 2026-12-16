# Lab 5: Work Stealing Between Ps

[简体中文](007-work-stealing.zh-CN.md) · [Lab 4: Global queue overflow](../006-global-runnable-queue/006-global-runnable-queue.md) · [Lab 3: The local runnable queue](../005-local-runnable-queue/005-local-runnable-queue.md) · [GMP source reading](../002-gmp-source-reading.md)

Use the same 64-worker burst as in Lab 3. Start with one P so every worker is created on P0 and the burst fits in its local queue. After the creation loop, call `runtime.GOMAXPROCS(2)` to make an initially empty P available. Look for a worker created on P0 whose **first** execution is on P1. [Standalone Go file](007-work-stealing.go)

## Build and record

Run these commands from this directory in the same shell. Use a host where the process can use two logical CPUs.

```sh
lab_dir=$(mktemp -d)
go build -o "$lab_dir/work-stealing" 007-work-stealing.go
GOMAXPROCS=1 GODEBUG=schedtrace=10 "$lab_dir/work-stealing" \
  -trace "$lab_dir/work-stealing.out" 2>"$lab_dir/work-stealing.sched"
head "$lab_dir/work-stealing.sched"
```

Look for `gomaxprocs=2` and two local queue counts after the change. One sample showed `runqueue=0 [ 27 23 ]`. At that instant, both Ps had local work and the global queue was empty.

## Find P1’s workers in the browser

```sh
go tool trace "$lab_dir/work-stealing.out"
```

If the browser does not open automatically, open the localhost URL from the terminal in Chrome or Chromium.

1. On the landing page, under **Event timelines for running goroutines**, click **View trace by proc**.
2. In **PROCS**, find `Proc 0` and `Proc 1`. Select an early `G<id> main.queueWorker` span on `Proc 1` and note its ID. To zoom in, press `3` and drag upward. Press `1` to return to selection mode.
3. From the landing page, open **User-defined regions** to find the two phases, `enqueue burst` and `enable second P`. Press `Ctrl+C` in the viewer terminal when you are done.

## Check where a worker first ran

Use the ID from your trace in place of `39`.

```sh
go tool trace -d=parsed "$lab_dir/work-stealing.out" | grep 'GoID=39 '
```

Read the P on the creation event and on the **first** `Runnable->Running` event for that `GoID`. In one run, these events were recorded for worker 39, with unrelated fields omitted.

```text
P=0  GoID=39  NotExist->Runnable
P=1  GoID=39  Runnable->Running
```

In that run, all 64 workers were created on P0 and 32 first ran on P1. The first start shows where each worker began executing. A later span can show where it resumed after preemption.

## Connect the result to `runqsteal`

The Go runtime initially enqueues each worker on the creating P. Adding P1 leaves P0’s existing queue in place. When an idle P looks for work, `stealWork` can call `runqsteal` to take roughly half of another P’s queued goroutines, run one, and keep the rest on its own local queue. The creation and first-run events, the small burst, and the queue samples together provide indirect evidence of that path. A direct record of each steal would require instrumentation inside the runtime. [Worker creation](https://go.dev/src/runtime/proc.go#L5334) · [P resizing](https://go.dev/src/runtime/proc.go#L6081) · [Work-stealing implementation](https://go.dev/src/runtime/proc.go#L7781)

Continue with [Lab 6: Blocking syscalls and P handoff](../008-blocking-syscall-handoff/008-blocking-syscall-handoff.md).
