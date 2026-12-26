//go:build arm64 || plan9_record

package mamabear

import (
	"fmt"
	"testing"
	"unsafe"

	"plan9asm/crypto/internal/golden"
)

type portFn = func(t *uint64, a *Element, n uint64)

// refSum is the scalar definition.
func refSum(t *[8]uint64, a []Element) {
	for i, x := range a {
		t[i%8] += x[0]
	}
}

// refFast is the same loop unrolled.
func refFast(t *[8]uint64, a []Element) {
	s0, s1, s2, s3, s4, s5, s6, s7 := t[0], t[1], t[2], t[3], t[4], t[5], t[6], t[7]
	for len(a) >= 8 {
		b := a[:8:8]
		s0 += b[0][0]
		s1 += b[1][0]
		s2 += b[2][0]
		s3 += b[3][0]
		s4 += b[4][0]
		s5 += b[5][0]
		s6 += b[6][0]
		s7 += b[7][0]
		a = a[8:]
	}
	*t = [8]uint64{s0, s1, s2, s3, s4, s5, s6, s7}
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		for _, n := range golden.Lens(20, 63, 64, 100) {
			for k := 0; k < 8; k++ {
				a := golden.Place[Element](k, 8*n)
				words := unsafe.Slice((*uint64)(unsafe.Pointer(unsafe.SliceData(a))), len(a))
				sum := golden.New[[8]uint64](k / 2)
				if k < 4 {
					golden.Fill(rng, words)
					golden.Fill(rng, sum[:])
				} else {
					golden.FillEdge(rng, words)
					golden.FillEdge(rng, sum[:])
				}
				want := *sum
				refSum(&want, a)
				first := unsafe.SliceData(a)
				c := rec.Case(im.Name, fmt.Sprint("n", n), sum, a)
				im.Fn(&sum[0], first, uint64(n))
				if d := golden.Diff(sum[:], want[:]); d != "" {
					t.Fatalf("%s n=%d k=%d: %s", im.Name, n, k, d)
				}
				c.Out(sum)
			}
		}
	})
}

func BenchmarkPort(b *testing.B) {
	for _, n := range []int{1, 4, 16, 128, 1024} {
		a := make([]Element, 8*n)
		for i := range a {
			a[i][0] = uint64(i) * 0x123456789
		}
		sums := make([][8]uint64, 8)
		label := fmt.Sprint("n=", n)
		golden.Bench(b, impls, label, 64*n, func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				fn(&sums[i&7][0], &a[0], uint64(n))
			}
		})
		golden.Ref(b, "go", label, 64*n, func(N int) {
			for i := 0; i < N; i++ {
				refFast(&sums[i&7], a)
			}
		})
	}
}
