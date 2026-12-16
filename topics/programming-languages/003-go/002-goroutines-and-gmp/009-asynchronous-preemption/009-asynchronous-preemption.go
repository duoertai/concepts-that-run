// Build once and compare the traces with asynchronous preemption enabled and disabled.
//
//	lab_dir=$(mktemp -d)
//	go build -o "$lab_dir/preemption" 009-asynchronous-preemption.go
//	GODEBUG=asyncpreemptoff=0 "$lab_dir/preemption" -trace "$lab_dir/async-on.out"
//	GODEBUG=asyncpreemptoff=1 "$lab_dir/preemption" -trace "$lab_dir/async-off.out"
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"runtime"
	"runtime/trace"
)

func main() {
	tracePath := flag.String("trace", "preemption.out", "execution trace output")
	iterations := flag.Int("iterations", 100_000_000, "loop iterations in the CPU worker")
	flag.Parse()
	if *iterations < 1 {
		log.Fatal("-iterations must be positive")
	}
	runtime.GOMAXPROCS(1)

	file, err := os.Create(*tracePath)
	if err != nil {
		log.Fatalf("create trace file: %v", err)
	}
	if err := trace.Start(file); err != nil {
		_ = file.Close()
		log.Fatalf("start trace: %v", err)
	}

	result := make(chan uint64)
	probeDone := make(chan struct{})
	go cpuWorker(*iterations, result, probeDone)
	checksum := <-result
	<-probeDone

	trace.Stop()
	if err := file.Close(); err != nil {
		log.Fatalf("close trace file: %v", err)
	}
	fmt.Printf("gomaxprocs=%d iterations=%d checksum=%016x trace=%s\n",
		runtime.GOMAXPROCS(0), *iterations, checksum, *tracePath)
}

func cpuWorker(iterations int, result chan<- uint64, probeDone chan<- struct{}) {
	// Queue the probe immediately before entering the loop. The region
	// identifies the workload in the trace, including the probe's creation.
	region := trace.StartRegion(context.Background(), "CPU workload")
	go latencyProbe(probeDone)

	// The finite loop has no calls, I/O, or explicit yields. Reporting the
	// checksum keeps the calculation observable in both runs.
	x := uint64(1)
	for range iterations {
		x ^= x << 13
		x ^= x >> 7
		x ^= x << 17
	}
	region.End()
	result <- x
}

func latencyProbe(done chan<- struct{}) {
	close(done)
}
