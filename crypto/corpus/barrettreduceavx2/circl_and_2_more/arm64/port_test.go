//go:build arm64 || plan9_record

// Origin: refValue from cloudflare/circl, pke/kyber/internal/common/field.go (BSD-3-Clause).

package common

import (
	"testing"

	"plan9asm/crypto/internal/golden"
)

type portFn = func(p *[256]int16)

const refQ = 3329

// refValue is barrettReduce of circl.
func refValue(x int16) int16 { return x - int16((int32(x)*20159)>>26)*refQ }

func refOp(p *[256]int16) {
	for i, x := range p {
		p[i] = refValue(x)
	}
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		k := 0
		run := func(group string, value func(i int) int16) {
			t.Helper()
			p := golden.Place[int16](k, 256)
			k++
			for i := range p {
				p[i] = value(i)
			}
			want := [256]int16(p)
			refOp(&want)
			c := rec.Case(im.Name, group, p)
			im.Fn((*[256]int16)(p))
			if d := golden.Diff(p, want[:]); d != "" {
				t.Fatalf("%s %s: %s", im.Name, group, d)
			}
			c.Out(p)
		}
		for hi := range 256 { // every value
			run("all", func(i int) int16 { return int16(hi<<8 + i) })
		}
		for range 16 { // multiples of q and their neighbours, everywhere
			run("multiples", func(int) int16 { return int16((rng.IntN(19)-9)*refQ + rng.IntN(3) - 1) })
		}
		for range 16 {
			run("random", func(int) int16 { return int16(rng.Uint32()) })
		}
	})
}

// TestPortReference compares the reference with the definition.
func TestPortReference(t *testing.T) {
	for v := range 1 << 16 {
		x := int16(v)
		// 0 <= x mod q <= q, and q only for negative multiples of q
		y := (int(x)%refQ + refQ) % refQ
		if y == 0 && x < 0 {
			y = refQ
		}
		if got := refValue(x); int(got) != y {
			t.Fatalf("%d: got %d want %d", x, got, y)
		}
	}
}

func BenchmarkPort(b *testing.B) {
	rng := golden.NewRand(3)
	x := new([8][256]int16) // calls do not wait for the stores of the previous one
	for i := range x {
		golden.Fill(rng, x[i][:])
	}
	golden.Bench(b, impls, "n=256", 512, func(fn portFn, N int) {
		for i := 0; i < N; i++ {
			fn(&x[i&7])
		}
	})
	golden.Ref(b, "go", "n=256", 512, func(N int) {
		for i := 0; i < N; i++ {
			refOp(&x[i&7])
		}
	})
}
