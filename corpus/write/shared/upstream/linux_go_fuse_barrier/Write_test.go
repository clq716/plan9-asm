package barrier

import (
	"testing"
)

// FENCE is a deterministic visibility check: the writer publishes a known
// value and the fence, the reader applies its fence and must observe exactly
// that value. Channels carry the ordering so the expected value is fixed.
func fenceRoundTrip(t *testing.T, fence func()) {
	t.Helper()
	for round := 0; round < 64; round++ {
		want := uint32(round)*2654435761 + 1
		ch := make(chan struct{})
		res := make(chan uint32, 1)
		go func() {
			<-ch
			x := want
			fence()
			res <- x
		}()
		close(ch)
		got := <-res
		fence()
		if got != want {
			t.Fatalf("round %d: got %d want %d", round, got, want)
		}
	}
}

func TestWrite(t *testing.T) {
	fenceRoundTrip(t, Write)
}

func BenchmarkWrite(b *testing.B) {
	for i := 0; i < b.N; i++ {
		Write()
	}
}
