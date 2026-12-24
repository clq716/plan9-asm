package runtime

import "testing"

// LFENCE is a serializing load fence with no return value. The observable
// contract is exact value/memory ordering on published values and no
// clobbering of caller registers or state.
func lfenceRoundTrip(t *testing.T, fence func()) {
	t.Helper()
	for round := 0; round < 64; round++ {
		want := uint32(round)*2654435761 + 1
		res := make(chan uint32, 1)
		go func() {
			x := want
			fence()
			res <- x
		}()
		got := <-res
		fence()
		if got != want {
			t.Fatalf("round %d: got %d want %d", round, got, want)
		}
	}
}

// TestLfenceKeepsCallerState checks that lfence() leaves the caller's
// registers and stack untouched: the accumulator must not change across the
// call and must still produce the expected sum.
func TestLfenceKeepsCallerState(t *testing.T) {
	const n = 4096
	acc := 0
	for i := 1; i <= n; i++ {
		before := acc
		lfence()
		if acc != before {
			t.Fatalf("iteration %d: accumulator changed across the fence: %d -> %d", i, before, acc)
		}
		acc += i
	}
	if want := n * (n + 1) / 2; acc != want {
		t.Fatalf("sum = %d, want %d", acc, want)
	}
}

func TestLfence(t *testing.T) {
	lfenceRoundTrip(t, lfence)

	// Repeated execution from concurrent goroutines must not fault or hang.
	done := make(chan struct{})
	go func() {
		for i := 0; i < 10000; i++ {
			lfence()
		}
		close(done)
	}()
	for i := 0; i < 10000; i++ {
		lfence()
	}
	<-done
}

func BenchmarkLfence(b *testing.B) {
	for i := 0; i < b.N; i++ {
		lfence()
	}
}
