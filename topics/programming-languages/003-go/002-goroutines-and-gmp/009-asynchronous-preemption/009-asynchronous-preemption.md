# Lab 7: Asynchronous Preemption

[简体中文](009-asynchronous-preemption.zh-CN.md) · [Lab 6: Blocking syscalls and P handoff](../008-blocking-syscall-handoff/008-blocking-syscall-handoff.md) · [GMP source reading](../002-gmp-source-reading.md#read-preemption-after-the-basic-path)

**Asynchronous preemption** lets Go interrupt a running goroutine at a point where it can safely save its state. The scheduler can then run another goroutine on the same P and resume the interrupted goroutine later. The interruption can happen in the middle of an ordinary CPU loop. [Go runtime preemption](https://go.dev/src/runtime/preempt.go#L5)

With `GOMAXPROCS=1`, a CPU worker queues a short probe goroutine, then enters a finite loop with no function calls. Measure how long the probe spends runnable before it gets the sole P. The checksum confirms both runs complete the same computation. [Standalone Go file](009-asynchronous-preemption.go)

## Record two traces

Build once from the lab directory and run the same binary twice. `asyncpreemptoff=1` disables signal-based asynchronous preemption. Synchronous safe points remain active in both runs. [Go runtime diagnostics](https://go.dev/src/runtime/extern.go#L227)

```sh
lab_dir=$(mktemp -d)
go build -o "$lab_dir/preemption" 009-asynchronous-preemption.go
GODEBUG=asyncpreemptoff=0 "$lab_dir/preemption" -trace "$lab_dir/async-on.out"
GODEBUG=asyncpreemptoff=1 "$lab_dir/preemption" -trace "$lab_dir/async-off.out"
```

The two checksums should match. If the CPU worker completes the loop before the scheduler preempts it in the enabled run, try a larger `-iterations` value in **both** commands.

## Find the pause in the browser

```sh
go tool trace "$lab_dir/async-on.out"
```

Keep the command running while you inspect the trace. If the browser does not open automatically, open the localhost URL printed in the terminal in Chrome or Chromium.

1. On the landing page, select **View trace by proc**. Below **STATS**, find **PROCS → Proc 0**. Look for the first `G<id> main.cpuWorker` span. In the enabled run, the CPU worker can pause and the probe can run on the same P before the worker resumes.
2. Press `3` and drag upward near the end of that first span to zoom in. Press `1` to select a span. The probe is short. To find both IDs, return to the landing page and open **Goroutine analysis**, then select `main.cpuWorker` or `main.latencyProbe`.
3. Press `Ctrl+C` in the terminal and run `go tool trace "$lab_dir/async-off.out"`. Compare the length of the initial CPU span and the position of the probe. Get the goroutine IDs again for this recording. Press `Ctrl+C` when you’re done.

## Measure how long the probe waits

Read the probe’s `NotExist->Runnable` and first `Runnable->Running` events. Replace `9` with the probe ID for the recording you open. Use `async-off.out` for the second run. [Go trace tool documentation](https://go.dev/src/cmd/trace/doc.go)

```sh
go tool trace -d=parsed "$lab_dir/async-on.out" \
  | grep -E 'GoID=9 (NotExist->Runnable|Runnable->Running)'
```

Subtract the first event’s `Time` from the second and divide by `1,000,000` to get milliseconds. In one macOS comparison with Go 1.27.5, the probe waited **13.49 ms** with asynchronous preemption enabled and **136.74 ms** with it disabled.

## Check which path preempted the CPU worker

Inspect the stack under a `Running->Runnable` event with `Reason="preempted"`. Replace `8` with the CPU worker ID. Run the same command on the off trace with its own worker ID.

```sh
go tool trace -d=parsed "$lab_dir/async-on.out" \
  | grep -A 10 'GoID=8 Running->Runnable Reason="preempted"'
```

- **Enabled.** The transition stack contains `runtime.asyncPreempt` and a frame inside the loop. The runtime interrupted the CPU worker at an asynchronous safe point, then the probe ran on P0.
- **Disabled.** The loop can run to its end before the probe gets P0. In the test run the trace still said `preempted`, with `runtime/trace.(*Region).End` on the stack. That call comes after the loop and provides a synchronous preemption point. To distinguish the two paths, read the transition stack along with the reason field. [Go runtime preemption paths](https://go.dev/src/runtime/preempt.go)
