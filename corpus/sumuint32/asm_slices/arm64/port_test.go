//go:build arm64 || plan9_record

package slices

import (
	"fmt"
	"slices"
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func(x []uint32, y []uint32)

// refSum is the scalar definition: an elementwise addition up to the shorter length.
func refSum(x, y []uint32) {
	n := min(len(x), len(y))
	x, y = x[:n], y[:n]
	for i, v := range y {
		x[i] += v
	}
}

func portCheck(t *testing.T, rec *golden.Recorder, im golden.Impl[portFn], group string, x, y []uint32) {
	t.Helper()
	want := slices.Clone(x)
	refSum(want, slices.Clone(y))
	c := rec.Case(im.Name, group, x, y)
	im.Fn(x, y)
	if d := golden.Diff(x, want); d != "" {
		t.Fatalf("%s %s len(x)=%d len(y)=%d: %s", im.Name, group, len(x), len(y), d)
	}
	c.Out(x)
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		for _, n := range golden.Lens(80, 95, 96, 97, 127, 128, 129, 500) {
			for k := 0; k < 6; k++ {
				nx, ny := n, n // the shorter slice decides
				switch k {
				case 2, 3:
					nx += 1 + rng.IntN(40)
				case 4, 5:
					ny += 1 + rng.IntN(40)
				}
				x, y := golden.Place[uint32](k, nx), golden.Place[uint32](k/2, ny)
				golden.Fill(rng, x)
				if k == 0 { // sums around the wrap-around
					golden.FillEdge(rng, x)
					golden.FillEdge(rng, y)
				} else {
					golden.Fill(rng, y)
				}
				portCheck(t, rec, im, fmt.Sprint("n", n), x, y)
			}
		}
		// The same slice twice doubles every element.
		for _, n := range golden.Lens(9, 31, 64, 100, 200, 300) {
			x := golden.Place[uint32](n, n)
			golden.Fill(rng, x)
			portCheck(t, rec, im, "alias", x, x)
		}
	})
}

func BenchmarkPort(b *testing.B) {
	for _, bytes := range []int{8, 24, 100 &^ 7, 256, 1024, 8192, 65536} {
		n := bytes / 4
		// Short inputs take turns, otherwise every call waits for the stores of the one before.
		rot := 1
		if bytes <= 256 {
			rot = 64
		}
		x, y := make([]uint32, rot*n), make([]uint32, n)
		golden.Fill(golden.NewRand(1), y)
		label := fmt.Sprint("n=", n)
		golden.Bench(b, impls, label, bytes, func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				at := i % rot * n
				fn(x[at:at+n], y)
			}
		})
		golden.Ref(b, "go", label, bytes, func(N int) {
			for i := 0; i < N; i++ {
				at := i % rot * n
				refSum(x[at:at+n], y)
			}
		})
	}
}
