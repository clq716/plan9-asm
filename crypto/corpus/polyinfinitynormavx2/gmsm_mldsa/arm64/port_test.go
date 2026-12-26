//go:build arm64 || plan9_record

package mldsa

import (
	"testing"

	"plan9asm/crypto/internal/golden"
)

type portFn = func(a *fieldElement) uint32

const refQ = 8380417

func refNorm(a *[256]fieldElement) uint32 {
	m := uint32(0)
	for _, v := range a {
		m = max(m, min(uint32(v), refQ-uint32(v)))
	}
	return m
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		place := 0
		run := func(group string, in *[256]fieldElement) {
			t.Helper()
			a := golden.New[[256]fieldElement](place)
			place++
			*a = *in
			want := refNorm(a)
			c := rec.Case(im.Name, group, a[:])
			got := im.Fn(&a[0])
			if got != want {
				t.Fatalf("%s %s: got %d want %d", im.Name, group, got, want)
			}
			c.Out(got)
		}
		var a [256]fieldElement
		run("zero", &a)
		big := []fieldElement{1, 2, 255, 65535, 65536, 1 << 19, refQ/2 - 1, refQ / 2}
		for i := range a { // the maximum at every position, from both sides
			v := big[(i+i/8)%len(big)]
			for _, v := range []fieldElement{v, (refQ - v) % refQ} {
				a = [256]fieldElement{}
				a[i] = v
				run("single", &a)
				for j := range a {
					a[j] = fieldElement(rng.Uint32() % 2)
				}
				a[i] = v
				run("single", &a)
			}
		}
		for k := 0; k < 64; k++ {
			for i := range a {
				a[i] = fieldElement(rng.Uint32() % refQ)
			}
			run("random", &a)
		}
	})
}

var portSink uint32

func BenchmarkPort(b *testing.B) {
	rng := golden.NewRand(3)
	a := new([256]fieldElement)
	for i := range a {
		a[i] = fieldElement(rng.Uint32() % 8380417)
	}
	golden.Bench(b, impls, "n=256", 1024, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			portSink += fn(&a[0])
		}
	})
	golden.Ref(b, "go", "n=256", 1024, func(N int) {
		for i := 0; i < N; i++ {
			portSink += refNorm(a)
		}
	})
}
