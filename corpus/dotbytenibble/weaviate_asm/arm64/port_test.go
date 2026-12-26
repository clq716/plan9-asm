//go:build arm64 || plan9_record

package asm

import (
	"fmt"
	"testing"
	"unsafe"

	"plan9asm/internal/golden"
)

type portFn = func(q, packed *byte, half int) uint32

func refSum(a, b []byte) (sum uint32) {
	n := len(b)
	a = a[:2*n]
	for i := range n {
		sum += uint32(a[i])*uint32(b[i]&15) + uint32(a[n+i])*uint32(b[i]>>4)
	}
	return sum
}

func portCheck(t *testing.T, rec *golden.Recorder, im golden.Impl[portFn], a, b []byte) {
	t.Helper()
	n := len(b)
	want := refSum(a, b)
	pa, pb := unsafe.SliceData(a), unsafe.SliceData(b)
	c := rec.Case(im.Name, fmt.Sprint("n", n), a, b)
	got := im.Fn(pa, pb, n)
	if got != want {
		t.Fatalf("%s n=%d: got %d want %d", im.Name, n, got, want)
	}
	c.Out(got)
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		for _, n := range golden.Lens(270, 511, 512, 513, 1000) {
			for k := 0; k < 4; k++ {
				a, b := golden.Place[byte](k, 2*n), golden.Place[byte](k+1, n)
				golden.Fill(rng, a)
				golden.Fill(rng, b)
				if k >= 2 { // the largest products, and zeros
					golden.FillEdge(rng, a)
					golden.FillEdge(rng, b)
				}
				portCheck(t, rec, im, a, b)
			}
		}
		// long input
		n := 80000
		a, b := golden.Buf[byte](2*n), golden.Buf[byte](n)
		for i := range a {
			a[i] = 255
		}
		for i := range b {
			b[i] = 255 ^ byte(rng.Uint32()>>28)
		}
		portCheck(t, rec, im, a, b)
	})
}

var (
	portSink  uint32
	portOther portFn // weaviate's own arm64 version
)

func BenchmarkPort(b *testing.B) {
	for _, n := range []int{8, 32, 100, 1024, 16384} {
		x, y := make([]byte, 2*n), make([]byte, n)
		rng := golden.NewRand(1)
		golden.Fill(rng, x)
		golden.Fill(rng, y)
		label, bytes := fmt.Sprint("n=", n), len(x)+n
		run := func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				portSink += fn(&x[0], &y[0], n)
			}
		}
		golden.Bench(b, impls, label, bytes, run)
		golden.Ref(b, "go", label, bytes, func(N int) {
			for i := 0; i < N; i++ {
				portSink += refSum(x, y)
			}
		})
		if portOther != nil {
			golden.Ref(b, "asm:other", label, bytes, func(N int) { run(portOther, N) })
		}
	}
}
