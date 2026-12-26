//go:build arm64 || plan9_record

// Origin: goInsert from parquet-go/parquet-go, bloom/block_optimized.go (Apache-2.0).

package bloom

import (
	"fmt"
	"math/rand/v2"
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func(f []Block, x []uint64)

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
		for _, blocks := range []int{1, 2, 3, 13, 100, 16397} { // few blocks: neighbours in x hit the same one
			lens := golden.Lens(20, 31, 32, 33, 71)
			if blocks > 100 {
				lens = []int{15, 16, 17, 18, 40} // large filters have a loop of their own
			}
			for _, n := range lens {
				f, x := golden.Place[Block](n, blocks), golden.Place[uint64](n/2, n)
				for i := range f {
					if clear(f[i][:]); n/2%2 == 0 {
						golden.Fill(rng, f[i][:])
						for j := range f[i] {
							f[i][j] &= Word(rng.Uint32())
						}
					}
				}
				for i := range x {
					x[i] = portHash(rng, rng.IntN(blocks), blocks, portKey(rng.IntN(100), rng.Uint32()))
				}
				want := append([]Block(nil), f...)
				for _, v := range x {
					refInsert(&want[refIndex(f, v)], uint32(v))
				}
				c := rec.Case(im.Name, fmt.Sprint("blocks", blocks), f, x)
				im.Fn(f, x)
				if d := golden.Diff(f, want); d != "" {
					t.Fatalf("%s %d blocks, %d values: %s", im.Name, blocks, n, d)
				}
				c.Out(f)
			}
		}
	})
}

func BenchmarkPort(b *testing.B) {
	for _, v := range []struct{ blocks, n int }{{1, 256}, {1024, 1}, {1024, 16}, {1024, 1024}, {16384, 1024}, {1 << 20, 4096}} { // up to 32 MB
		f, x, label := make([]Block, v.blocks), make([]uint64, 16*v.n), fmt.Sprint("blocks=", v.blocks, " n=", v.n)
		golden.Fill(golden.NewRand(2), x)
		for i := range f {
			f[i][0] = 1 // no page faults while measuring
		}
		part := func(i int) []uint64 { return x[i%16*v.n:][:v.n] }
		golden.Bench(b, impls, label, 0, func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				fn(f, part(i))
			}
		})
		golden.Ref(b, "go", label, 0, func(N int) {
			for i := 0; i < N; i++ {
				for _, v := range part(i) {
					goInsert(&f[(v>>32)*uint64(len(f))>>32], uint32(v))
				}
			}
		})
	}
}
