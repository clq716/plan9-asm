//go:build arm64 || plan9_record

package roaring

import (
	"fmt"
	"math/bits"
	"slices"
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func(dst, a, b []uint64) uint64

func refAndCard(dst, a, b []uint64) (n uint64) {
	dst, b = dst[:len(a)], b[:len(a)]
	for i, x := range a {
		x &= b[i]
		dst[i] = x
		n += uint64(bits.OnesCount64(x))
	}
	return n
}

func portCheck(t *testing.T, rec *golden.Recorder, im golden.Impl[portFn], group string, dst, a, b []uint64) {
	t.Helper()
	want := slices.Clone(dst)
	n := refAndCard(want, slices.Clone(a), slices.Clone(b))
	c := rec.Case(im.Name, group, dst, a, b)
	got := im.Fn(dst, a, b)
	if got != n {
		t.Fatalf("%s %s n=%d: got %d bits, want %d", im.Name, group, len(a), got, n)
	}
	if d := golden.Diff(dst, want); d != "" {
		t.Fatalf("%s %s n=%d: %s", im.Name, group, len(a), d)
	}
	c.Out(got, dst)
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		for _, n := range golden.Lens(70, 127, 128, 129, 239, 240, 241, 255, 256, 257, 495, 496, 4097, 8209, 10000) {
			for k := 0; k < 8; k++ {
				nd, nb := n, n // dst and b may be longer than a
				switch k {
				case 4, 5:
					nd += 1 + n%7
				case 6, 7:
					nb += 1 + n%7
				}
				dst, a, b := golden.Place[uint64](k/4, nd), golden.Place[uint64](k, n), golden.Place[uint64](k/2, nb)
				golden.Fill(rng, dst)
				golden.Fill(rng, a)
				golden.Fill(rng, b)
				if k == 3 { // every bit of the result is set
					for i := range a {
						a[i], b[i] = ^uint64(0), ^uint64(0)
					}
				}
				portCheck(t, rec, im, fmt.Sprint("n", n), dst, a, b)
			}
		}
	})
}

// TestPortAlias passes the same slice more than once.
func TestPortAlias(t *testing.T) {
	rec := golden.Open(t, "alias")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(2)
		for _, n := range []int{1, 2, 3, 7, 8, 15, 16, 40, 77} {
			for k, name := range []string{"dst is a", "dst is b", "a is b", "all the same"} {
				v, w := golden.Place[uint64](n+k, n), golden.Place[uint64](n+k+1, n)
				golden.Fill(rng, v)
				golden.Fill(rng, w)
				switch k {
				case 0:
					portCheck(t, rec, im, name, v, v, w)
				case 1:
					portCheck(t, rec, im, name, v, w, v)
				case 2:
					portCheck(t, rec, im, name, v, w, w)
				case 3:
					portCheck(t, rec, im, name, v, v, v)
				}
			}
		}
	})
}

var portSink uint64

func BenchmarkPort(b *testing.B) {
	for _, n := range []int{1, 4, 15, 64, 1024, 8192} {
		dst, x, y := make([]uint64, n), make([]uint64, n), make([]uint64, n)
		rng := golden.NewRand(1)
		golden.Fill(rng, x)
		golden.Fill(rng, y)
		label := fmt.Sprint("n=", n)
		golden.Bench(b, impls, label, 8*n, func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				portSink += fn(dst, x, y)
			}
		})
		golden.Ref(b, "go", label, 8*n, func(N int) {
			for i := 0; i < N; i++ {
				portSink += refAndCard(dst, x, y)
			}
		})
	}
}
