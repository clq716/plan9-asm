//go:build arm64 || plan9_record

package simdjson

import (
	"fmt"
	"testing"
	"unsafe"

	"plan9asm/internal/golden"
)

type portFn = func(structurals_in, whitespace, quote_mask, quote_bits uint64, prev unsafe.Pointer) uint64

// refFinalizeBits decides bit by bit. before(i) says whether position i-1 allows a
// value to start at i.
func refFinalizeBits(structurals, whitespace, quoteMask, quoteBits, prev uint64) (out, next uint64) {
	bit := func(x uint64, i int) bool { return x>>i&1 == 1 }
	pred := func(i int) bool {
		return bit(quoteBits, i) || bit(whitespace, i) || bit(structurals, i) && !bit(quoteMask, i)
	}
	for i := 0; i < 64; i++ {
		inside, quote := bit(quoteMask, i), bit(quoteBits, i)
		// the original ORs the whole previous word, not only bit 0
		after := bit(prev, i) || i > 0 && pred(i-1)
		var yes bool
		switch {
		case quote:
			yes = inside // opening quotes stay, closing ones do not
		case inside:
			yes = false
		default:
			yes = bit(structurals, i) || after && !bit(whitespace, i)
		}
		if yes {
			out |= 1 << i
		}
	}
	if pred(63) {
		next = 1
	}
	return out, next
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		for i := 0; i < 1500; i++ {
			var a [4]uint64
			prev := golden.New[uint64](i)
			switch {
			case i < 64: // all combinations of the inputs in one bit, and as neighbours
				for j := range a {
					if i>>j&1 == 1 {
						a[j] = 1 << 63
					}
					if i>>j&3 == 1 {
						a[j] |= 1 << 62
					}
				}
				*prev = uint64(i >> 4 & 1)
			default:
				for j := range a {
					a[j] = rng.Uint64()
					for k := rng.IntN(4); k > 0; k-- { // sparse masks as in real text
						a[j] &= rng.Uint64()
					}
				}
				switch i % 4 {
				case 0, 1:
					*prev = uint64(i & 1)
				case 2:
					*prev = rng.Uint64()
				case 3:
					*prev = rng.Uint64() & rng.Uint64() & rng.Uint64()
				}
			}
			want, next := refFinalizeBits(a[0], a[1], a[2], a[3], *prev)
			before := *prev
			c := rec.Case(im.Name, fmt.Sprint("i", i/50), a, prev)
			got := im.Fn(a[0], a[1], a[2], a[3], unsafe.Pointer(prev))
			if got != want || *prev != next {
				t.Fatalf("%s %#x prev=%#x: got %#x, %#x want %#x, %#x", im.Name, a, before, got, *prev, want, next)
			}
			c.Out(got, prev)
		}
	})
}

// goFinalize is the same bit arithmetic in Go.
func goFinalize(structurals, whitespace, quoteMask, quoteBits uint64, prev *uint64) uint64 {
	f := structurals&^quoteMask | quoteBits
	p := f | whitespace
	r := f | (p<<1|*prev)&^(whitespace|quoteMask)
	*prev = p >> 63
	return r & (quoteMask | ^quoteBits)
}

//go:noinline
func goFinalizeCall(structurals, whitespace, quoteMask, quoteBits uint64, prev *uint64) uint64 {
	return goFinalize(structurals, whitespace, quoteMask, quoteBits, prev)
}

func TestGo(t *testing.T) {
	rng := golden.NewRand(2)
	for i := 0; i < 1000; i++ {
		s, w, m, q, prev := rng.Uint64(), rng.Uint64(), rng.Uint64(), rng.Uint64(), rng.Uint64()
		want, next := refFinalizeBits(s, w, m, q, prev)
		if got := goFinalize(s, w, m, q, &prev); got != want || prev != next {
			t.Fatal(i)
		}
	}
}

var portSink uint64

func BenchmarkPort(b *testing.B) {
	rng := golden.NewRand(3)
	var x [256]uint64
	for i := range x {
		x[i] = rng.Uint64() & rng.Uint64()
	}
	var prev uint64
	golden.Bench(b, impls, "call", 0, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			j := i * 4 % 256
			portSink += fn(x[j], x[j+1], x[j+2], x[j+3], unsafe.Pointer(&prev))
		}
	})
	golden.Ref(b, "go", "call", 0, func(N int) {
		for i := 0; i < N; i++ {
			j := i * 4 % 256
			portSink += goFinalizeCall(x[j], x[j+1], x[j+2], x[j+3], &prev)
		}
	})
	golden.Ref(b, "go-inline", "call", 0, func(N int) {
		for i := 0; i < N; i++ {
			j := i * 4 % 256
			portSink += goFinalize(x[j], x[j+1], x[j+2], x[j+3], &prev)
		}
	})
}
