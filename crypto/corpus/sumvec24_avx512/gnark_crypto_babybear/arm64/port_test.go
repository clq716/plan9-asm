//go:build arm64 || plan9_record

package babybear

import (
	"fmt"
	"testing"

	"plan9asm/crypto/internal/golden"
)

type portFn = func(t *uint64, a *Element)

// refSum is the scalar definition.
func refSum(a *Element) (sum uint64) {
	for _, x := range a {
		sum += uint64(x)
	}
	return sum
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		run := func(group string, k int, fill func(a []uint32)) {
			t.Helper()
			a, sum := golden.New[Element](k), golden.New[uint64](k/2)
			fill(a[:])
			want := refSum(a)
			c := rec.Case(im.Name, group, a)
			im.Fn(sum, a)
			if *sum != want {
				t.Fatalf("%s %s k=%d: got %#x, want %#x", im.Name, group, k, *sum, want)
			}
			c.Out(sum)
		}
		for k := 0; k < 64; k++ {
			run(fmt.Sprint("random ", k/8), k, func(a []uint32) { golden.Fill(rng, a) })
			run(fmt.Sprint("edge ", k/8), k, func(a []uint32) { golden.FillEdge(rng, a) })
		}
		for k := 0; k < 4; k++ {
			run("all ones", k, func(a []uint32) {
				for i := range a {
					a[i] = 1<<32 - 1
				}
			})
		}
		for at := range (Element{}) {
			run("single", at, func(a []uint32) {
				clear(a)
				a[at] = 1<<32 - 1
			})
		}
	})
}

func BenchmarkPort(b *testing.B) {
	in := make([]Element, 16)
	out := make([]uint64, 16)
	rng := golden.NewRand(1)
	for i := range in {
		golden.Fill(rng, in[i][:])
	}
	golden.Bench(b, impls, "block", 96, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			fn(&out[i&15], &in[i&15])
		}
	})
	golden.Ref(b, "go", "block", 96, func(N int) {
		for i := 0; i < N; i++ {
			out[i&15] = refSum(&in[i&15])
		}
	})
}
