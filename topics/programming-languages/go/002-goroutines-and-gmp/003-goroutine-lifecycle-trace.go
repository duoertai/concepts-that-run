// Run this file directly with:
//
//	go run 003-goroutine-lifecycle-trace.go -trace lifecycle.out -procs 1
//
// To open the recorded timeline in a browser, run:
//
//	go tool trace lifecycle.out
//
// In Goroutine analysis, select main.main.func1 and click the ID printed as
// worker GoID. Open the terminal's localhost URL if needed.
//
// The program records a Go execution trace, then decodes the runtime's own
// StateTransition events. The printed state, GoID, M, and P values come from
// the runtime trace rather than application-level state labels.
package main

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
	"regexp"
	"runtime"
	"runtime/trace"
	"strconv"
	"strings"
	"sync"
	"time"
)

var (
	// These patterns match the text emitted by `go tool trace -d=parsed`.
	// The log marker gives us the worker's runtime GoID; the transition lines
	// then let us follow that same goroutine through the runtime states.
	workerLogRE = regexp.MustCompile(`^M=(-?\d+) P=(-?\d+) G=(\d+) Log .*Category="lifecycle" Message="worker"`)
	stateRE     = regexp.MustCompile(`^M=(-?\d+) P=(-?\d+) G=-?\d+ StateTransition Time=(\d+) GoID=(\d+) ([A-Za-z]+)->([A-Za-z]+) Reason="([^"]*)"`)
)

type stateEvent struct {
	// These fields are the runtime's own transition data, including the M and
	// P that were recorded for each event.
	m      int64
	p      int64
	time   int64
	from   string
	to     string
	reason string
}

func main() {
	tracePath := flag.String("trace", "goroutine-lifecycle.out", "execution trace output")
	procs := flag.Int("procs", 1, "GOMAXPROCS value, or 0 to keep the default")
	wait := flag.Duration("wait", 100*time.Millisecond, "time to leave the worker blocked")
	analyze := flag.Bool("analyze", true, "decode the trace and print runtime transitions")
	flag.Parse()

	if *procs < 0 {
		log.Fatal("-procs must be >= 0")
	}
	if *wait < 0 {
		log.Fatal("-wait must be >= 0")
	}
	if *procs > 0 {
		// Pin the experiment to a known processor count so the resulting M/P
		// behavior is easier to compare across runs.
		runtime.GOMAXPROCS(*procs)
	}

	// Start tracing before creating the worker so its creation and complete
	// lifecycle are present in the trace.
	traceFile, err := os.Create(*tracePath)
	if err != nil {
		log.Fatalf("create trace file: %v", err)
	}
	if err := trace.Start(traceFile); err != nil {
		_ = traceFile.Close()
		log.Fatalf("start trace: %v", err)
	}

	ctx, task := trace.NewTask(context.Background(), "goroutine-lifecycle")
	// The channel receive below is a real blocking operation. Closing release
	// later causes the runtime to report the worker becoming runnable again.
	release := make(chan struct{})
	var worker sync.WaitGroup
	worker.Add(1)

	go func() {
		defer worker.Done()
		// This marker only identifies the worker in the decoded trace. It
		// does not describe the worker's runtime state.
		trace.Log(ctx, "lifecycle", "worker")
		<-release
		var checksum uint64
		for i := uint64(0); i < 1<<20; i++ {
			checksum += i
		}
		_ = checksum
	}()

	// The delay creates an observable blocked interval. We do not print a
	// guessed state; the analyzer below must find the runtime's actual event.
	time.Sleep(*wait)
	close(release)
	worker.Wait()

	task.End()
	trace.Stop()
	if err := traceFile.Close(); err != nil {
		log.Fatalf("close trace file: %v", err)
	}

	fmt.Printf("trace=%s gomaxprocs=%d wait=%s\n", *tracePath, runtime.GOMAXPROCS(0), *wait)
	if *analyze {
		if err := printWorkerStates(*tracePath); err != nil {
			log.Fatalf("analyze trace: %v", err)
		}
	}
}

func printWorkerStates(tracePath string) error {
	// Reuse the Go toolchain's trace decoder instead of depending on an
	// undocumented in-process runtime API for goroutine state inspection.
	cmd := exec.Command("go", "tool", "trace", "-d=parsed", tracePath)
	output, err := cmd.Output()
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			return fmt.Errorf("go tool trace: %w: %s", err, strings.TrimSpace(string(exitErr.Stderr)))
		}
		return fmt.Errorf("go tool trace: %w", err)
	}

	workerID, err := findWorkerID(output)
	if err != nil {
		return err
	}
	events := findWorkerStates(output, workerID)
	if len(events) == 0 {
		return fmt.Errorf("no runtime state transitions found for worker GoID=%d", workerID)
	}

	base := events[0].time
	fmt.Printf("worker GoID=%d\n", workerID)
	fmt.Println("delta_us  M           P  transition                 reason")
	for _, event := range events {
		delta := float64(event.time-base) / 1_000
		fmt.Printf("%8.1f  %-10d  %-2d %-25s %s\n", delta, event.m, event.p, event.from+" -> "+event.to, event.reason)
	}
	return nil
}

func findWorkerID(output []byte) (uint64, error) {
	// The application-level marker is used only to correlate the trace with
	// the worker goroutine; it is not a substitute for a runtime state.
	scanner := bufio.NewScanner(strings.NewReader(string(output)))
	for scanner.Scan() {
		match := workerLogRE.FindStringSubmatch(scanner.Text())
		if len(match) == 0 {
			continue
		}
		id, err := strconv.ParseUint(match[3], 10, 64)
		if err != nil {
			return 0, fmt.Errorf("parse worker GoID: %w", err)
		}
		return id, nil
	}
	if err := scanner.Err(); err != nil {
		return 0, fmt.Errorf("scan decoded trace: %w", err)
	}
	return 0, fmt.Errorf("worker marker not found in decoded trace")
}

func findWorkerStates(output []byte, workerID uint64) []stateEvent {
	// Filter the runtime's StateTransition records by the GoID discovered from
	// the marker, preserving the M/P values attached to each transition.
	var events []stateEvent
	scanner := bufio.NewScanner(strings.NewReader(string(output)))
	for scanner.Scan() {
		match := stateRE.FindStringSubmatch(scanner.Text())
		if len(match) == 0 {
			continue
		}
		id, err := strconv.ParseUint(match[4], 10, 64)
		if err != nil || id != workerID {
			continue
		}
		m, errM := strconv.ParseInt(match[1], 10, 64)
		p, errP := strconv.ParseInt(match[2], 10, 64)
		timestamp, errTime := strconv.ParseInt(match[3], 10, 64)
		if errM != nil || errP != nil || errTime != nil {
			continue
		}
		events = append(events, stateEvent{
			m:      m,
			p:      p,
			time:   timestamp,
			from:   match[5],
			to:     match[6],
			reason: match[7],
		})
	}
	return events
}
