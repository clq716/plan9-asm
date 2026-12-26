//go:build arm64 || plan9_record

// Origin: goCheck from parquet-go/parquet-go, bloom/block_optimized.go (Apache-2.0).

package bloom

import (
	"fmt"
	"math/rand/v2"
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func(f []Block, x uint64) bool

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
		for _, n := range []int{1, 2, 3, 5, 8, 13, 100} {
			for k := range 84 {
				f := golden.Place[Block](k, n)
				for i := range f {
					golden.Fill(rng, f[i][:])
				}
				at := []int{0, n - 1, rng.IntN(n)}[k%3]
				x := portHash(rng, at, n, portKey(k, rng.Uint32()))
				if refIndex(f, x) != at {
					t.Fatalf("n=%d x=%#x does not select block %d", n, x, at)
				}
				state := k % portStates
				if k >= 65 && n%2 == 1 {
					state = 8 // only the tested bits are set
				}
				portState(rng, &f[at], uint32(x), state)
				want := refCheck(&f[at], uint32(x))
				c := rec.Case(im.Name, fmt.Sprint("n", n), f, x)
				got := im.Fn(f, x)
				if got != want || goCheck(&f[at], uint32(x)) != want {
					t.Fatalf("%s n=%d x=%#x: %v, want %v", im.Name, n, x, got, want)
				}
				c.Out(got)
			}
		}
	})
}

var portSink int

func BenchmarkPort(b *testing.B) {
	rng := golden.NewRand(2)
	for _, label := range []string{"present", "absent"} {
		// 128 KB. Of the bits of absent values about half are set.
		f, x := make([]Block, 4096), make([]uint64, 4096)
		for i := range f {
			golden.Fill(rng, f[i][:])
		}
		golden.Fill(rng, x)
		if label == "present" {
			for _, v := range x {
				for j, m := range refMask(uint32(v)) {
					f[refIndex(f, v)][j] |= m
				}
			}
		}
		golden.Bench(b, impls, label, 0, func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				if fn(f, x[i&4095]) {
					portSink++
				}
			}
		})
		golden.Ref(b, "go", label, 0, func(N int) {
			for i := 0; i < N; i++ {
				if v := x[i&4095]; goCheck(&f[(v>>32)*uint64(len(f))>>32], uint32(v)) {
					portSink++
				}
			}
		})
	}
}
