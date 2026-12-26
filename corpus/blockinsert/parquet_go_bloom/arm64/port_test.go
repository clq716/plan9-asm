//go:build arm64 || plan9_record

// Origin: goInsert from parquet-go/parquet-go, bloom/block_optimized.go (Apache-2.0).

package bloom

import (
	"fmt"
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func(b *Block, x uint32)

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

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		for k := range 200 {
			x := portKey(k, rng.Uint32())
			for state := range 4 {
				b := golden.New[Block](state)
				if clear(b[:]); state > 1 {
					golden.Fill(rng, b[:])
				}
				want := *b
				refInsert(&want, x)
				other := *b
				goInsert(&other, x)
				c := rec.Case(im.Name, fmt.Sprint("x", k/4), b, x)
				im.Fn(b, x)
				if *b != want || other != want {
					t.Fatalf("%s x=%#x state %d: %x, want %x", im.Name, x, state, *b, want)
				}
				c.Out(b)
			}
		}
	})
}

func BenchmarkPort(b *testing.B) {
	for _, n := range []int{1, 1024} { // the same block again and again, or different ones
		blocks, label := make([]Block, n), fmt.Sprint("blocks=", n)
		golden.Bench(b, impls, label, 0, func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				fn(&blocks[i&(n-1)], uint32(i)*0x9e3779b1)
			}
		})
		golden.Ref(b, "go", label, 0, func(N int) {
			for i := 0; i < N; i++ {
				goInsert(&blocks[i&(n-1)], uint32(i)*0x9e3779b1)
			}
		})
	}
}
