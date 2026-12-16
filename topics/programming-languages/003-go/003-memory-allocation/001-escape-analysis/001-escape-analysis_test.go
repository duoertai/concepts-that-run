// Inspect escape decisions and measure allocations with:
//
//	go test -run '^$' -gcflags=-m=2 001-escape-analysis_test.go
//	go test -run '^$' -bench . -benchmem 001-escape-analysis_test.go
package escapeanalysis

import "testing"

var (
	resultSink      uint64
	retainedPointer *uint64
)

// Keep the call boundary visible. The compiler can still analyze what happens
// to the pointer passed into the function.
//
//go:noinline
func readValue(p *uint64) uint64 {
	return *p
}

func BenchmarkLocalPointer(b *testing.B) {
	for b.Loop() {
		value := uint64(42)
		resultSink = readValue(&value)
	}
}

func BenchmarkEscapingPointer(b *testing.B) {
	for b.Loop() {
		value := uint64(42)
		resultSink = readValue(&value)
		// The global can still reference value after this iteration ends.
		retainedPointer = &value
	}
	retainedPointer = nil
}
