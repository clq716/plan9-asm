package lscq

import (
	"runtime"
	"sync"
	"testing"
)

const firstBit = uint64(1) << 63

// The amd64 slice returns whatever happens to be in AX: BTSQ with a memory
// destination never loads it, so only the memory effect is asserted there.
// The arm64 slice returns the value it stored.
func TestAtomicTestAndSetFirstBit(t *testing.T) {
	cases := []uint64{
		0,
		1,
		firstBit,
		firstBit - 1,
		0x0123456789abcdef,
		0xfedcba9876543210,
	}
	for _, in := range cases {
		want := in | firstBit

		v := in
		got := atomicTestAndSetFirstBit(&v)
		if v != want {
			t.Fatalf("in=%#x: memory = %#x, want %#x", in, v, want)
		}
		if runtime.GOARCH == "arm64" && got != want {
			t.Fatalf("in=%#x: returned %#x, want %#x", in, got, want)
		}

		// Setting an already set bit leaves the word untouched.
		again := atomicTestAndSetFirstBit(&v)
		if v != want {
			t.Fatalf("in=%#x: memory = %#x after the second call, want %#x", in, v, want)
		}
		if runtime.GOARCH == "arm64" && again != want {
			t.Fatalf("in=%#x: second call returned %#x, want %#x", in, again, want)
		}
	}

	// Only bit 63 may change.
	v := uint64(0)
	atomicTestAndSetFirstBit(&v)
	if v != firstBit {
		t.Fatalf("memory = %#x, want %#x", v, firstBit)
	}
}

func TestAtomicTestAndSetFirstBitConcurrent(t *testing.T) {
	const goroutines = 8
	const base = uint64(0x0123456789abcdef)

	word := base
	var wg sync.WaitGroup
	wg.Add(goroutines)
	for i := 0; i < goroutines; i++ {
		go func() {
			defer wg.Done()
			atomicTestAndSetFirstBit(&word)
		}()
	}
	wg.Wait()

	if want := base | firstBit; word != want {
		t.Fatalf("word = %#x, want %#x", word, want)
	}
}

func BenchmarkAtomicTestAndSetFirstBit(b *testing.B) {
	word := uint64(0)
	for i := 0; i < b.N; i++ {
		atomicTestAndSetFirstBit(&word)
	}
	if word != firstBit {
		b.Fatalf("word = %#x, want %#x", word, firstBit)
	}
}
