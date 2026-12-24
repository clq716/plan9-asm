package disruptor

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestStoreReleasePublishesValue(t *testing.T) {
	var slot atomic.Int64
	for _, want := range []int64{1, -1, 0, 1 << 62, -(1 << 62), 42, 1<<63 - 1, -1 << 63} {
		storeRelease(&slot, want)
		if got := slot.Load(); got != want {
			t.Fatalf("after storeRelease(%d): Load() = %d, want %d", want, got, want)
		}
	}
}

func TestStoreReleaseWritesOnlyTheGivenSlot(t *testing.T) {
	var a, b atomic.Int64
	a.Store(7)
	b.Store(9)
	storeRelease(&a, 11)
	if got := a.Load(); got != 11 {
		t.Fatalf("target slot = %d, want 11", got)
	}
	if got := b.Load(); got != 9 {
		t.Fatalf("neighbouring slot = %d, want 9 (storeRelease wrote outside its argument)", got)
	}
}

// A release store must publish the caller's earlier writes: a reader that sees
// the sequence must also see the payload written before it.
func TestStoreReleaseOrdersEarlierWrites(t *testing.T) {
	const published = int64(1)
	payload := make([]int64, 64)
	var seq atomic.Int64

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		deadline := time.Now().Add(5 * time.Second)
		for seq.Load() != published {
			if time.Now().After(deadline) {
				t.Errorf("reader never observed the published sequence %d", published)
				return
			}
		}
		for i, v := range payload {
			if v != int64(i+1) {
				t.Errorf("payload[%d] = %d, want %d (write before the release store is not visible)", i, v, int64(i+1))
				return
			}
		}
	}()

	for i := range payload {
		payload[i] = int64(i + 1)
	}
	storeRelease(&seq, published)
	wg.Wait()
}

func BenchmarkStoreRelease(b *testing.B) {
	var slot atomic.Int64
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		storeRelease(&slot, int64(i))
	}
}
