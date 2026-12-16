// Run this lab on macOS or Linux:
//
//	go run 008-blocking-syscall-handoff.go -mode channel -trace channel-wait.out
//	go run 008-blocking-syscall-handoff.go -mode syscall -trace syscall-wait.out
//
// Open each trace with go tool trace. Compare View trace by proc and
// View trace by thread to follow the P and M separately.
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"runtime"
	"runtime/trace"
	"syscall"
)

func main() {
	mode := flag.String("mode", "channel", "wait mechanism: channel or syscall")
	tracePath := flag.String("trace", "", "execution trace output (default <mode>-wait.out)")
	flag.Parse()

	if *mode != "channel" && *mode != "syscall" {
		log.Fatalf("unknown -mode %q (choose channel or syscall)", *mode)
	}
	if *tracePath == "" {
		*tracePath = *mode + "-wait.out"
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

	var checksum uint64
	var runErr error
	if *mode == "channel" {
		checksum = runChannel()
	} else {
		checksum, runErr = runSyscall()
	}
	trace.Stop()
	closeErr := file.Close()
	if runErr != nil {
		log.Fatal(runErr)
	}
	if closeErr != nil {
		log.Fatalf("close trace file: %v", closeErr)
	}

	fmt.Printf("mode=%s gomaxprocs=%d checksum=%016x trace=%s\n",
		*mode, runtime.GOMAXPROCS(0), checksum, *tracePath)
}

func runChannel() uint64 {
	startWork := make(chan struct{})
	result := make(chan uint64)
	release := make(chan struct{})
	done := make(chan struct{})
	go progressWorker(startWork, result)
	go channelWaiter(startWork, release, done)

	checksum := <-result
	close(release)
	<-done
	return checksum
}

func channelWaiter(startWork chan<- struct{}, release <-chan struct{}, done chan<- struct{}) {
	// Let the other worker run just before attempting the blocking operation.
	close(startWork)
	<-release
	close(done)
}

func runSyscall() (uint64, error) {
	// Use blocking file descriptors and read directly through syscall.Read.
	var pipe [2]int
	if err := syscall.Pipe(pipe[:]); err != nil {
		return 0, fmt.Errorf("create pipe: %w", err)
	}
	defer syscall.Close(pipe[0])

	startWork := make(chan struct{})
	result := make(chan uint64)
	done := make(chan error, 1)
	go progressWorker(startWork, result)
	go syscallWaiter(pipe[0], startWork, done)

	checksum := <-result
	// Closing the only writer makes the empty pipe deliver EOF to the reader.
	if err := syscall.Close(pipe[1]); err != nil {
		return 0, fmt.Errorf("close pipe writer: %w", err)
	}
	if err := <-done; err != nil {
		return 0, fmt.Errorf("read pipe: %w", err)
	}
	return checksum, nil
}

func syscallWaiter(readFD int, startWork chan<- struct{}, done chan<- error) {
	var buf [1]byte
	close(startWork)
	for {
		_, err := syscall.Read(readFD, buf[:])
		if err == syscall.EINTR {
			continue
		}
		done <- err
		return
	}
}

func progressWorker(startWork <-chan struct{}, result chan<- uint64) {
	<-startWork
	x := uint64(1)
	for range 3_000_000 {
		x ^= x << 13
		x ^= x >> 7
		x ^= x << 17
	}
	result <- x
}
