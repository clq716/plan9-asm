package runtime

import "testing"

// LFENCE/MFENCE are serializing load/store fences, unprivileged on x86.
// The observable contract is correct execution with exact memory ordering
// on published values (fenceRoundTrip pattern from the A03 barrier batch).
func fenceRoundTrip(t *testing.T, fence func()) {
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

func TestMfence(t *testing.T) {
	fenceRoundTrip(t, Mfence)
}

func BenchmarkMfence(b *testing.B) {
	for i := 0; i < b.N; i++ {
		Mfence()
	}
}
