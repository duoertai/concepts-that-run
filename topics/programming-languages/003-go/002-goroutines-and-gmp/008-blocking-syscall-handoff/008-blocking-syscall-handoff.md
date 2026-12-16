# Lab 6: Blocking Syscalls and P Handoff

[简体中文](008-blocking-syscall-handoff.zh-CN.md) · [Lab 5: Work stealing](../007-work-stealing/007-work-stealing.md) · [GMP source reading](../002-gmp-source-reading.md#follow-a-blocking-syscall)

With `GOMAXPROCS=1`, compare a goroutine waiting to receive on a channel with a goroutine blocked in `syscall.Read` on an empty pipe. In each run, the waiter gives a second goroutine the signal to start CPU work immediately before attempting its wait. The main goroutine releases the waiter after the CPU work finishes. [Standalone Go file](008-blocking-syscall-handoff.go)

## Record both waits

Run these commands from the lab directory on macOS or Linux. The program uses `syscall.Pipe` and `syscall.Read` directly in syscall mode so the pipe read can block the calling OS thread. The two runs should report the same checksum.

```sh
lab_dir=$(mktemp -d)
go run 008-blocking-syscall-handoff.go -mode channel -trace "$lab_dir/channel-wait.out"
go run 008-blocking-syscall-handoff.go -mode syscall -trace "$lab_dir/syscall-wait.out"
```

## Compare the processor and thread views

Start with the syscall trace. Keep the command running while inspecting it. If the browser does not open automatically, paste the localhost URL from the terminal into Chrome or Chromium.

```sh
go tool trace "$lab_dir/syscall-wait.out"
```

1. On the landing page, click **View trace by proc**. Below **STATS**, find **PROCS → Proc 0**. Look near the start for `main.syscallWaiter`, followed by `main.progressWorker` on the same P. Press `3` and drag upward to zoom in, then press `1` to select a span.
2. Return to the landing page and open **View trace by thread**. Find the `main.syscallWaiter` span and the `syscall` bar below it. Click the syscall bar to see its duration and the read stack. Find `main.progressWorker` on another **Thread** lane and check that its execution overlaps the read horizontally. If the labels are crowded, **Goroutine analysis** lists `main.syscallWaiter` and `main.progressWorker` so you can look up their IDs.
3. Press `Ctrl+C` in the terminal, then run `go tool trace "$lab_dir/channel-wait.out"`. Look for `main.channelWaiter` before and after the wait, and `main.progressWorker` running while the waiter is parked. Compare their **Thread** lanes. When you finish, press `Ctrl+C` again.

In three test runs on macOS with Go 1.27.5, the channel waiter and progress worker used the same M. In the syscall runs, a different M ran the progress worker while the original M was still in the read. Both cases ran the progress worker on P0.

## Verify the handoff in runtime events

Use **Goroutine analysis** to find both IDs. The command below uses worker `8` and waiter `9` from one syscall run. Substitute the IDs from your trace. [Go trace tool documentation](https://go.dev/src/cmd/trace/doc.go)

```sh
go tool trace -d=parsed "$lab_dir/syscall-wait.out" | grep -E 'GoID=(8|9) |ProcID=0 '
```

In that run, these events appeared in order. Unrelated fields are omitted.

```text
M=8495767168  P=0  GoID=9  Running->Syscall
M=6161608704  P=0  GoID=8  Runnable->Running
M=8495767168  P=0  GoID=9  Syscall->Runnable
```

The middle event occurred while the waiter was still in the syscall. Its `P=0` matches the entry event, and its `M` differs. In the channel trace, the corresponding entry is `Running->Waiting` with reason `chan receive`. Parking the G frees its M to run other Go work. A blocked read occupies its M, and the runtime can retake P0 and hand it to another M through `retake` and `handoffp`. [Channel park path](https://go.dev/src/runtime/proc.go#L4265) · [Syscall retake path](https://go.dev/src/runtime/proc.go#L6681)

Continue with [Lab 7: Asynchronous preemption](../009-asynchronous-preemption/009-asynchronous-preemption.md).
