package lscq

import (
	"runtime"
	"sync"
	"testing"
)

const secondBit = uint64(1) << 62

// The amd64 slice returns whatever happens to be in AX: BTSQ with a memory
// destination never loads it, so only the memory effect is asserted there.
// The arm64 slice returns the value it stored.
func TestAtomicTestAndSetSecondBit(t *testing.T) {
	cases := []uint64{
		0,
		1,
		secondBit,
		secondBit - 1,
		0x0123456789abcdef,
		0xfedcba9876543210,
	}
	for _, in := range cases {
		want := in | secondBit

		v := in
		got := atomicTestAndSetSecondBit(&v)
		if v != want {
			t.Fatalf("in=%#x: memory = %#x, want %#x", in, v, want)
		}
		if runtime.GOARCH == "arm64" && got != want {
			t.Fatalf("in=%#x: returned %#x, want %#x", in, got, want)
		}

		// Setting an already set bit leaves the word untouched.
		again := atomicTestAndSetSecondBit(&v)
		if v != want {
			t.Fatalf("in=%#x: memory = %#x after the second call, want %#x", in, v, want)
		}
		if runtime.GOARCH == "arm64" && again != want {
			t.Fatalf("in=%#x: second call returned %#x, want %#x", in, again, want)
		}
	}

	// Bit 63 must stay clear: this slice only touches bit 62.
	v := uint64(0)
	atomicTestAndSetSecondBit(&v)
	if v != secondBit {
		t.Fatalf("memory = %#x, want %#x", v, secondBit)
	}
}

func TestAtomicTestAndSetSecondBitConcurrent(t *testing.T) {
	const goroutines = 8
	const base = uint64(0x0123456789abcdef)

	word := base
	var wg sync.WaitGroup
	wg.Add(goroutines)
	for i := 0; i < goroutines; i++ {
		go func() {
			defer wg.Done()
			atomicTestAndSetSecondBit(&word)
		}()
	}
	wg.Wait()

	if want := base | secondBit; word != want {
		t.Fatalf("word = %#x, want %#x", word, want)
	}
}

func BenchmarkAtomicTestAndSetSecondBit(b *testing.B) {
	word := uint64(0)
	for i := 0; i < b.N; i++ {
		atomicTestAndSetSecondBit(&word)
	}
	if word != secondBit {
		b.Fatalf("word = %#x, want %#x", word, secondBit)
	}
}
