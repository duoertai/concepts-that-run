// Build and run the lab to watch a second P pick up work from a burst.
//
//	lab_dir=$(mktemp -d)
//	go build -o "$lab_dir/work-stealing" 007-work-stealing.go
//	GOMAXPROCS=1 GODEBUG=schedtrace=10 "$lab_dir/work-stealing" -trace "$lab_dir/work-stealing.out"
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"runtime"
	"runtime/trace"
	"sync"
)

func main() {
	tracePath := flag.String("trace", "work-stealing.out", "execution trace output")
	iterations := flag.Int("iterations", 1_000_000, "loop iterations per worker")
	flag.Parse()
	if *iterations < 1 {
		log.Fatal("-iterations must be positive")
	}

	// Start with one P so all workers are created by the same P.
	runtime.GOMAXPROCS(1)

	file, err := os.Create(*tracePath)
	if err != nil {
		log.Fatalf("create trace file: %v", err)
	}
	if err := trace.Start(file); err != nil {
		_ = file.Close()
		log.Fatalf("start trace: %v", err)
	}

	// Match the local-queue lab. The burst fits inside the regular local queue.
	const workers = 64
	var checksums [workers]uint64
	var done sync.WaitGroup
	done.Add(workers)

	ctx := context.Background()
	burst := trace.StartRegion(ctx, "enqueue burst")
	for i := range checksums {
		go queueWorker(*iterations, &checksums[i], &done)
	}
	burst.End()

	// Make an initially empty P available after the creation loop.
	trace.WithRegion(ctx, "enable second P", func() {
		runtime.GOMAXPROCS(2)
	})
	done.Wait()

	trace.Stop()
	if err := file.Close(); err != nil {
		log.Fatalf("close trace file: %v", err)
	}

	var checksum uint64
	for _, value := range checksums {
		checksum += value
	}
	fmt.Printf("gomaxprocs=%d workers=%d iterations_per_worker=%d checksum=%016x trace=%s\n",
		runtime.GOMAXPROCS(0), workers, *iterations, checksum, *tracePath)
}

func queueWorker(iterations int, checksum *uint64, done *sync.WaitGroup) {
	// Use the same fixed CPU loop as the other queue labs.
	x := uint64(1)
	for range iterations {
		x ^= x << 13
		x ^= x >> 7
		x ^= x << 17
	}
	*checksum = x
	done.Done()
}
