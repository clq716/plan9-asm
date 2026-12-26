//go:build arm64 || plan9_record

package curve25519

import (
	"fmt"
	"testing"
	"unsafe"

	"plan9asm/crypto/internal/golden"
)

type portFn = func(inout *[5]uint64, v uint64)

// refCswap is the definition: the bits set in -v are exchanged between the two
// halves.
func refCswap(x [20]uint64, v uint64) [20]uint64 {
	for i := 0; i < 10; i++ {
		for b := 0; b < 64; b++ {
			if (-v)>>b&1 == 1 {
				p, q := x[i]>>b&1, x[i+10]>>b&1
				x[i] ^= (p ^ q) << b
				x[i+10] ^= (p ^ q) << b
			}
		}
	}
	return x
}

// portCswapGo is the plain Go version for the benchmark.
func portCswapGo(x *[20]uint64, v uint64) {
	m := -v
	for i := 0; i < 10; i++ {
		t := (x[i] ^ x[i+10]) & m
		x[i] ^= t
		x[i+10] ^= t
	}
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		for i := 0; i < 600; i++ {
			v := []uint64{0, 1, 0, 1, 2, 3, 1 << 63, ^uint64(0), rng.Uint64()}[i%9]
			x := golden.New[[20]uint64](i)
			golden.Fill(rng, x[:])
			if i%5 == 0 {
				copy(x[10:], x[:10]) // equal halves
				x[rng.IntN(20)] ^= 1 << rng.IntN(64)
			}
			want := refCswap(*x, v)
			c := rec.Case(im.Name, fmt.Sprint("i", i/15), x, v)
			im.Fn((*[5]uint64)(unsafe.Pointer(x)), v)
			c.Out(x)
			if *x != want {
				t.Fatalf("%s v=%#x: got %x want %x", im.Name, v, *x, want)
			}
		}
	})
}

func BenchmarkPort(b *testing.B) {
	rng := golden.NewRand(3)
	var x [20]uint64
	golden.Fill(rng, x[:])
	p := (*[5]uint64)(unsafe.Pointer(&x))
	golden.Bench(b, impls, "call", 160, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			fn(p, uint64(i&1))
		}
	})
	golden.Ref(b, "go", "call", 160, func(N int) {
		for i := 0; i < N; i++ {
			portCswapGo(&x, uint64(i&1))
		}
	})
}
