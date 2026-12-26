//go:build arm64 || plan9_record

// Origin: goInsert from parquet-go/parquet-go, bloom/block_optimized.go (Apache-2.0).

package bloom

import (
	"fmt"
	"math/rand/v2"
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func(f []Block, x uint64)

var refSalt = [8]uint32{0x47b6137b, 0x44974d91, 0x8824ad5b, 0xa2b7289d, 0x705495c7, 0x2df1424b, 0x9efc4947, 0x5c6bfb31}

// refMask has one bit per word, as in the specification of the Parquet format.
func refMask(x uint32) (m Block) {
	for i := range m {
		m[i] = 1 << (x * refSalt[i] >> 27)
	}
	return m
}

// portKey returns the bit selectors: every single bit, runs of ones, for every word
// products x*salt just below and at a multiple of 2^27, where the selected bit
// changes, and random values.
func portKey(k int, random uint32) uint32 {
	switch {
	case k < 32:
		return 1 << k
	case k < 64:
		return ^uint32(0) >> (k - 32)
	case k == 64:
		return 0
	case k < 81:
		salt := refSalt[(k-65)%8]
		inverse := salt // modulo 8, every step doubles the number of right bits
		for range 4 {
			inverse *= 2 - salt*inverse
		}
		return (random&^(1<<27-1) - uint32(k-65)/8) * inverse
	}
	return random
}

func refInsert(b *Block, x uint32) {
	for i, m := range refMask(x) {
		b[i] |= m
	}
}

// goInsert is the unrolled code that upstream uses without assembly.
func goInsert(b *Block, x uint32) {
	b[0] |= 1 << (x * 0x47b6137b >> 27)
	b[1] |= 1 << (x * 0x44974d91 >> 27)
	b[2] |= 1 << (x * 0x8824ad5b >> 27)
	b[3] |= 1 << (x * 0xa2b7289d >> 27)
	b[4] |= 1 << (x * 0x705495c7 >> 27)
	b[5] |= 1 << (x * 0x2df1424b >> 27)
	b[6] |= 1 << (x * 0x9efc4947 >> 27)
	b[7] |= 1 << (x * 0x5c6bfb31 >> 27)
}

func refIndex(f []Block, x uint64) int { return int((x >> 32) * uint64(len(f)) >> 32) }

// portHash returns a value that selects block at of n. The upper half is the
// smallest or the largest one that does, or something between.
func portHash(rng *rand.Rand, at, n int, low uint32) uint64 {
	first := (uint64(at)<<32 + uint64(n) - 1) / uint64(n)
	last := (uint64(at+1)<<32 - 1) / uint64(n)
	hi := first
	switch rng.IntN(3) {
	case 0:
		hi = last
	case 1:
		hi += rng.Uint64N(last - first + 1)
	}
	return hi<<32 | uint64(low)
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		for _, n := range []int{1, 2, 3, 5, 8, 13, 100} {
			for k := range 84 {
				f := golden.Place[Block](k, n)
				for i := range f {
					if clear(f[i][:]); k%2 == 0 {
						golden.Fill(rng, f[i][:])
					}
				}
				at := []int{0, n - 1, rng.IntN(n)}[k%3]
				x := portHash(rng, at, n, portKey(k, rng.Uint32()))
				if refIndex(f, x) != at {
					t.Fatalf("n=%d x=%#x does not select block %d", n, x, at)
				}
				want := append([]Block(nil), f...)
				refInsert(&want[at], uint32(x))
				c := rec.Case(im.Name, fmt.Sprint("n", n), f, x)
				im.Fn(f, x)
				if d := golden.Diff(f, want); d != "" {
					t.Fatalf("%s n=%d x=%#x: %s", im.Name, n, x, d)
				}
				c.Out(f)
			}
		}
	})
}

func BenchmarkPort(b *testing.B) {
	x := make([]uint64, 4096)
	golden.Fill(golden.NewRand(2), x)
	for _, n := range []int{1, 1024} {
		f, label := make([]Block, n), fmt.Sprint("blocks=", n)
		golden.Bench(b, impls, label, 0, func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				fn(f, x[i&4095])
			}
		})
		golden.Ref(b, "go", label, 0, func(N int) {
			for i := 0; i < N; i++ {
				v := x[i&4095]
				goInsert(&f[(v>>32)*uint64(len(f))>>32], uint32(v))
			}
		})
	}
}
