// Build and run the binary to see a burst spill into the global queue.
//
//	lab_dir=$(mktemp -d)
//	go build -o "$lab_dir/global-queue" 006-global-runnable-queue.go
//	GOMAXPROCS=1 GODEBUG=schedtrace=10 "$lab_dir/global-queue" -trace "$lab_dir/global-queue.out"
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
	tracePath := flag.String("trace", "global-queue.out", "execution trace output")
	iterations := flag.Int("iterations", 1_000_000, "loop iterations per worker")
	flag.Parse()
	if *iterations < 1 {
		log.Fatal("-iterations must be positive")
	}

	// Match the local-queue lab's single P and per-worker workload.
	runtime.GOMAXPROCS(1)

	file, err := os.Create(*tracePath)
	if err != nil {
		log.Fatalf("create trace file: %v", err)
	}
	if err := trace.Start(file); err != nil {
		_ = file.Close()
		log.Fatalf("start trace: %v", err)
	}

	// A burst this large can fill the local queue and spill work globally.
	const workers = 768
	var checksums [workers]uint64
	var done sync.WaitGroup
	done.Add(workers)

	burst := trace.StartRegion(context.Background(), "enqueue burst")
	for i := range checksums {
		go queueWorker(*iterations, &checksums[i], &done)
	}
	burst.End()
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
	// Each worker has its own result slot and does fixed CPU work.
	x := uint64(1)
	for range iterations {
		x ^= x << 13
		x ^= x >> 7
		x ^= x << 17
	}
	*checksum = x
	done.Done()
}
