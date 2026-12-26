package big

import (
	"math/rand"
	"testing"
)

// Word mirrors the upstream math/big Word type.
type Word = uint64

// rshVURef mirrors math/big arith.go rshVU_g: z = x>>s with the next higher
// word shifted into each lower word, returning the bits shifted out of x[0]
// (c = x[0] << (64-s)). 1 <= s <= 63.
func rshVURef(z, x []uint64, s uint) uint64 {
	sh := 64 - s
	for i := 0; i < len(x)-1; i++ {
		z[i] = x[i]>>s | x[i+1]<<sh
	}
	z[len(x)-1] = x[len(x)-1] >> s
	return x[0] << sh
}

func TestRshVU(t *testing.T) {
	rng := rand.New(rand.NewSource(2837301))
	shifts := []uint{1, 2, 3, 15, 16, 17, 31, 32, 33, 61, 62, 63}
	for _, n := range []int{1, 2, 3, 4, 5, 7, 8, 9, 16, 17} {
		for _, s := range shifts {
			// Guard words before and after x and z detect out-of-range reads/writes.
			xBuf := make([]uint64, n+2)
			zBuf := make([]uint64, n+2)
			for j := range xBuf {
				xBuf[j] = rng.Uint64()
			}
			xGuard0, xGuardN := xBuf[0], xBuf[n+1]
			for j := range zBuf {
				zBuf[j] = 0xA5A5A5A5A5A5A5A5
			}
			x := xBuf[1 : 1+n]
			z := zBuf[1 : 1+n]
			want := make([]uint64, n)
			wc := rshVURef(want, x, s)
			c := rshVU(z, x, s)
			if c != wc {
				t.Fatalf("n=%d s=%d: c = %#x want %#x", n, s, c, wc)
			}
			for j := range z {
				if z[j] != want[j] {
					t.Fatalf("n=%d s=%d word %d: got %#x want %#x", n, s, j, z[j], want[j])
				}
			}
			if zBuf[0] != 0xA5A5A5A5A5A5A5A5 || zBuf[n+1] != 0xA5A5A5A5A5A5A5A5 {
				t.Fatalf("n=%d s=%d: z guard overwritten: %#x %#x", n, s, zBuf[0], zBuf[n+1])
			}
			if xBuf[0] != xGuard0 || xBuf[n+1] != xGuardN {
				t.Fatalf("n=%d s=%d: x guard modified", n, s)
			}
			// In-place operation (z and x are the same slice).
			ip := make([]uint64, n)
			copy(ip, x)
			c2 := rshVU(ip, ip, s)
			if c2 != wc {
				t.Fatalf("n=%d s=%d in-place: c = %#x want %#x", n, s, c2, wc)
			}
			for j := range ip {
				if ip[j] != want[j] {
					t.Fatalf("n=%d s=%d in-place word %d: got %#x want %#x", n, s, j, ip[j], want[j])
				}
			}
		}
	}
	// Exhaustive shift sweep over random words.
	for s := uint(1); s <= 63; s++ {
		n := 1 + int(s%9)
		x := make([]uint64, n)
		for j := range x {
			x[j] = rng.Uint64()
		}
		z := make([]uint64, n)
		want := make([]uint64, n)
		wc := rshVURef(want, x, s)
		if c := rshVU(z, x, s); c != wc {
			t.Fatalf("sweep s=%d: c = %#x want %#x", s, c, wc)
		}
		for j := range z {
			if z[j] != want[j] {
				t.Fatalf("sweep s=%d word %d: got %#x want %#x", s, j, z[j], want[j])
			}
		}
	}
}

func BenchmarkRshVU(b *testing.B) {
	x := make([]uint64, 8)
	z := make([]uint64, 8)
	rng := rand.New(rand.NewSource(1))
	for j := range x {
		x[j] = rng.Uint64()
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		rshVU(z, x, uint(i%63+1))
	}
}
