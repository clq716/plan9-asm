//go:build arm64 || plan9_record

package mldsa

import (
	"testing"

	"plan9asm/crypto/internal/golden"
)

type portFn = func(a *int32) uint32

// refNorm ignores MinInt32, as the AVX2 version does.
func refNorm(a *[256]int32) uint32 {
	m := int64(0)
	for _, v := range a {
		if v != -1<<31 {
			m = max(m, int64(v), -int64(v))
		}
	}
	return uint32(m)
}

func refFast(a *[256]int32) uint32 {
	m := int32(0)
	for _, v := range a {
		m = max(m, v, -v)
	}
	return uint32(m)
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		place := 0
		run := func(group string, in *[256]int32) {
			t.Helper()
			a := golden.New[[256]int32](place)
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
		var a [256]int32
		run("zero", &a)
		big := []int32{1, 2, 255, 65535, 65536, 1 << 19, 8380416, 1<<31 - 1}
		for i := range a { // the maximum at every position, from both sides
			v := big[(i+i/8)%len(big)]
			for _, v := range []int32{v, -v} {
				a = [256]int32{}
				a[i] = v
				run("single", &a)
				for j := range a {
					a[j] = int32(rng.Uint32() % 2)
				}
				a[i] = v
				run("single", &a)
			}
		}
		for k := 0; k < 64; k++ {
			for i := range a {
				a[i] = int32(rng.Uint32()) >> (k % 32)
			}
			run("random", &a)
		}
		for i := 0; i < 256; i++ { // the most negative integer does not count
			var a [256]int32
			for j := range a {
				a[j] = -1 << 31
			}
			run("MinInt32", &a)
			a[i] = -7
			run("MinInt32", &a)
		}
	})
}

var portSink uint32

func BenchmarkPort(b *testing.B) {
	rng := golden.NewRand(3)
	a := new([256]int32)
	for i := range a {
		a[i] = int32(rng.Uint32()%8380417) - 4190208
	}
	golden.Bench(b, impls, "n=256", 1024, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			portSink += fn(&a[0])
		}
	})
	golden.Ref(b, "go", "n=256", 1024, func(N int) {
		for i := 0; i < N; i++ {
			portSink += refFast(a)
		}
	})
}
