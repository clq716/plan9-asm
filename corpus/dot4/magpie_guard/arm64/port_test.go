//go:build arm64 || plan9_record

package guard

import (
	"fmt"
	"testing"
	"unsafe"

	"plan9asm/internal/golden"
)

type portFn = func(a, b *int8, k int, out *[4]int32)

type portImpl struct {
	fn   portFn
	step int // k must be a multiple of it
}

// refDot4 uses the first n columns; the rows of b are len(a) apart.
func refDot4(a, b []int8, n int, out *[4]int32) {
	for j := range out {
		row := b[j*len(a):][:len(a)]
		sum := int32(0)
		for i, v := range a[:n] {
			sum += int32(v) * int32(row[i])
		}
		out[j] = sum
	}
}

func TestPort(t *testing.T) {
	rec, short := golden.Open(t, "port"), golden.Open(t, "step16")
	golden.Each(t, impls, func(im golden.Impl[portImpl]) {
		rng := golden.NewRand(1)
		check := func(k int, a, b []int8) {
			if k%im.Fn.step != 0 {
				return
			}
			rec := rec
			if k%32 != 0 {
				rec = short // only the SSE2 version takes these
			}
			var want [4]int32
			refDot4(a, b, k, &want)
			out := golden.New[[4]int32](k / 16)
			pa, pb := unsafe.SliceData(a), unsafe.SliceData(b)
			c := rec.Case(im.Name, fmt.Sprint("k", k), a, b)
			im.Fn.fn(pa, pb, k, out)
			if *out != want {
				t.Fatalf("%s k=%d: got %v want %v", im.Name, k, *out, want)
			}
			c.Out(out)
		}
		for k := 0; k <= 400; k += 16 {
			for p := 0; p < 6; p++ {
				a, b := golden.Place[int8](p, k), golden.Place[int8](p+1, 4*k)
				golden.Fill(rng, a)
				golden.Fill(rng, b)
				if p >= 4 { // -128*-128 and the like, and zeros
					golden.FillEdge(rng, a)
					golden.FillEdge(rng, b)
				}
				check(k, a, b)
			}
		}
		// the sums exceed 2^31
		a, b := golden.Buf[int8](160000), golden.Buf[int8](4*160000)
		for i := range a {
			a[i] = -128
		}
		for i := range b {
			b[i] = -128 + int8(i&1)
		}
		check(len(a), a, b)
	})
}

var portOther portFn // the project's own arm64 version

func BenchmarkPort(b *testing.B) {
	for _, k := range []int{32, 128, 384, 1536} {
		x, y := make([]int8, k), make([]int8, 4*k)
		rng := golden.NewRand(1)
		golden.Fill(rng, x)
		golden.Fill(rng, y)
		var out [4]int32
		label := fmt.Sprint("k=", k)
		run := func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				fn(&x[0], &y[0], k, &out)
			}
		}
		golden.Bench(b, impls, label, 5*k, func(im portImpl, N int) { run(im.fn, N) })
		golden.Ref(b, "go", label, 5*k, func(N int) {
			for i := 0; i < N; i++ {
				refDot4(x, y, k, &out)
			}
		})
		if portOther != nil {
			golden.Ref(b, "asm:other", label, 5*k, func(N int) { run(portOther, N) })
		}
	}
}
