//go:build arm64 || plan9_record

// Origin: goCheck from parquet-go/parquet-go, bloom/block_optimized.go (Apache-2.0).

package bloom

import (
	"fmt"
	"math/rand/v2"
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func(b *Block, x uint32) bool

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

func refCheck(b *Block, x uint32) bool {
	m := refMask(x)
	for i := range b {
		if b[i]&m[i] == 0 {
			return false
		}
	}
	return true
}

// goCheck is the unrolled code that upstream uses without assembly.
func goCheck(b *Block, x uint32) bool {
	return b[0]&(1<<(x*0x47b6137b>>27)) != 0 &&
		b[1]&(1<<(x*0x44974d91>>27)) != 0 &&
		b[2]&(1<<(x*0x8824ad5b>>27)) != 0 &&
		b[3]&(1<<(x*0xa2b7289d>>27)) != 0 &&
		b[4]&(1<<(x*0x705495c7>>27)) != 0 &&
		b[5]&(1<<(x*0x2df1424b>>27)) != 0 &&
		b[6]&(1<<(x*0x9efc4947>>27)) != 0 &&
		b[7]&(1<<(x*0x5c6bfb31>>27)) != 0
}

// portStates is the number of states that portState prepares.
const portStates = 12

// portState fills b: exactly the bits of x, all of them but one, everything but one
// of them, or random words.
func portState(rng *rand.Rand, b *Block, x uint32, k int) {
	m := refMask(x)
	switch {
	case k < 8:
		*b = m
		for i := range b {
			b[i] |= Word(rng.Uint32()) & Word(rng.Uint32())
		}
		b[k] &^= m[k]
	case k == 8:
		*b = m
	case k == 9:
		*b = Block{}
	case k == 10:
		for i := range b {
			b[i] = ^m[i]
		}
	default:
		for i := range b {
			b[i] = m[i] | Word(rng.Uint32())
		}
	}
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		for k := range 110 {
			x := portKey(k, rng.Uint32())
			for state := range portStates {
				b := golden.New[Block](state + k)
				portState(rng, b, x, state)
				want := refCheck(b, x)
				c := rec.Case(im.Name, fmt.Sprint("x", k/4), b, x)
				got := im.Fn(b, x)
				if got != want || goCheck(b, x) != want {
					t.Fatalf("%s x=%#x state %d: %v, want %v", im.Name, x, state, got, want)
				}
				c.Out(got)
			}
		}
	})
}

var portSink int

func BenchmarkPort(b *testing.B) {
	rng := golden.NewRand(2)
	// The filter answers yes for all values, or no after a random number of words.
	for _, label := range []string{"present", "absent"} {
		x, blocks := make([]uint32, 4096), make([]Block, 4096)
		for i := range x {
			x[i] = rng.Uint32()
			for j, m := range refMask(x[i]) {
				blocks[i][j] = Word(rng.Uint32())
				if label == "present" {
					blocks[i][j] |= m
				}
			}
		}
		golden.Bench(b, impls, label, 0, func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				if fn(&blocks[i&4095], x[i&4095]) {
					portSink++
				}
			}
		})
		golden.Ref(b, "go", label, 0, func(N int) {
			for i := 0; i < N; i++ {
				if goCheck(&blocks[i&4095], x[i&4095]) {
					portSink++
				}
			}
		})
	}
}
