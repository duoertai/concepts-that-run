// Record two traces with the same workload:
//
//	go run 004-gomaxprocs-trace.go -procs 1 -trace procs-1.out
//	go run 004-gomaxprocs-trace.go -procs 2 -trace procs-2.out
//
// Open each file with go tool trace, then select View trace by proc.
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"runtime"
	"runtime/trace"
)

func main() {
	procs := flag.Int("procs", 1, "GOMAXPROCS value")
	tracePath := flag.String("trace", "gomaxprocs.out", "execution trace output")
	iterations := flag.Int("iterations", 100_000_000, "loop iterations per worker")
	flag.Parse()

	if *procs < 1 || *iterations < 1 {
		log.Fatal("-procs and -iterations must be positive")
	}
	runtime.GOMAXPROCS(*procs)

	file, err := os.Create(*tracePath)
	if err != nil {
		log.Fatalf("create trace file: %v", err)
	}
	if err := trace.Start(file); err != nil {
		_ = file.Close()
		log.Fatalf("start trace: %v", err)
	}

	const workers = 2
	ready := make(chan struct{})
	start := make(chan struct{})
	results := make(chan uint64, workers)
	for range workers {
		go cpuWorker(*iterations, ready, start, results)
	}
	// Release both workers once they have reported that they are ready.
	for range workers {
		<-ready
	}
	close(start)

	first, second := <-results, <-results
	trace.Stop()
	if err := file.Close(); err != nil {
		log.Fatalf("close trace file: %v", err)
	}

	fmt.Printf("trace=%s gomaxprocs=%d workers=%d iterations_per_worker=%d checksums=%016x,%016x\n",
		*tracePath, runtime.GOMAXPROCS(0), workers, *iterations, first, second)
}

func cpuWorker(iterations int, ready chan<- struct{}, start <-chan struct{}, results chan<- uint64) {
	ready <- struct{}{}
	<-start

	// This fixed iteration loop does CPU work without allocations or I/O.
	// Reporting the checksum makes that work observable.
	x := uint64(1)
	for range iterations {
		x ^= x << 13
		x ^= x >> 7
		x ^= x << 17
	}
	results <- x
}
