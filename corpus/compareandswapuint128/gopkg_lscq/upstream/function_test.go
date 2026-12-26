package lscq

import (
	"sync"
	"sync/atomic"
	"testing"
	"unsafe"
)

// uint128 and arm64HasAtomics are the package symbols the slices reference;
// both are declared upstream in collection/lscq/asm.go and asm_arm64.go.
type uint128 [2]uint64

var arm64HasAtomics = true

// aligned returns a 16-byte aligned uint128 slot, which CMPXCHG16B requires.
func aligned(t testing.TB) *uint128 {
	t.Helper()
	buf := make([]uint64, 8)
	for i := 0; i+1 < len(buf); i++ {
		if uintptr(unsafe.Pointer(&buf[i]))%16 == 0 {
			return (*uint128)(unsafe.Pointer(&buf[i]))
		}
	}
	t.Fatal("no 16-byte aligned slot in the scratch buffer")
	return nil
}

func TestCompareAndSwapUint128(t *testing.T) {
	addr := aligned(t)
	// arm64 picks the CASPD path when arm64HasAtomics is set and the
	// LDAXP/STLXP loop otherwise; amd64 always uses CMPXCHG16B.
	for _, hasAtomics := range []bool{true, false} {
		arm64HasAtomics = hasAtomics

		*addr = uint128{1, 2}
		if !compareAndSwapUint128(addr, 1, 2, 3, 4) {
			t.Fatalf("hasAtomics=%v: swap reported failure", hasAtomics)
		}
		if *addr != (uint128{3, 4}) {
			t.Fatalf("hasAtomics=%v: memory = %v, want [3 4]", hasAtomics, *addr)
		}

		if compareAndSwapUint128(addr, 1, 2, 9, 9) {
			t.Fatalf("hasAtomics=%v: swapped on a low-word mismatch", hasAtomics)
		}
		if *addr != (uint128{3, 4}) {
			t.Fatalf("hasAtomics=%v: memory = %v after failed swap, want [3 4]", hasAtomics, *addr)
		}

		if compareAndSwapUint128(addr, 3, 5, 9, 9) {
			t.Fatalf("hasAtomics=%v: swapped on a high-word mismatch", hasAtomics)
		}
		if *addr != (uint128{3, 4}) {
			t.Fatalf("hasAtomics=%v: memory = %v after failed swap, want [3 4]", hasAtomics, *addr)
		}

		if !compareAndSwapUint128(addr, 3, 4, 0, 0) {
			t.Fatalf("hasAtomics=%v: second swap reported failure", hasAtomics)
		}
		if *addr != (uint128{0, 0}) {
			t.Fatalf("hasAtomics=%v: memory = %v, want [0 0]", hasAtomics, *addr)
		}
	}
}

func TestCompareAndSwapUint128SingleWinner(t *testing.T) {
	const goroutines = 8
	addr := aligned(t)
	*addr = uint128{0, 0}

	var wg sync.WaitGroup
	var wins atomic.Int32
	wg.Add(goroutines)
	for i := 1; i <= goroutines; i++ {
		go func(v uint64) {
			defer wg.Done()
			if compareAndSwapUint128(addr, 0, 0, v, v) {
				wins.Add(1)
			}
		}(uint64(i))
	}
	wg.Wait()

	if got := wins.Load(); got != 1 {
		t.Fatalf("successful swaps = %d, want 1", got)
	}
	if addr[0] != addr[1] || addr[0] == 0 || addr[0] > goroutines {
		t.Fatalf("memory = %v, want one installed [v v] with 1 <= v <= %d", *addr, goroutines)
	}
}

func BenchmarkCompareAndSwapUint128(b *testing.B) {
	addr := aligned(b)
	*addr = uint128{1, 2}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if !compareAndSwapUint128(addr, 1, 2, 3, 4) {
			b.Fatal("expected swap")
		}
		*addr = uint128{1, 2}
	}
}
