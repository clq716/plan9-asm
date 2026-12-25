package bytealg

import (
	"bytes"
	"fmt"
	"testing"

	upstream "plan9asm/amd64_arm64_opt/Compare/upstream"
	"plan9asm/amd64_arm64_opt/internal/check"
)

type optFn = func(a, b []byte) int

var impls = []check.Impl[optFn]{
	{Name: "official", Fn: check.Cast[optFn](upstream.OfficialCompare)},
	{Name: "opt", Need: "sve", Fn: Compare},
}

func ref(a, b []byte) int {
	for i := range min(len(a), len(b)) {
		if a[i] != b[i] {
			if a[i] < b[i] {
				return -1
			}
			return 1
		}
	}
	switch {
	case len(a) < len(b):
		return -1
	case len(a) > len(b):
		return 1
	}
	return 0
}

func TestOpt(t *testing.T) {
	rec := check.Open(t)
	check.Each(t, impls, func(im check.Impl[optFn]) {
		rng := check.NewRand(1) // the same inputs for every implementation
		one := func(a, b []byte) {
			r := rec.Case(im.Name, fmt.Sprint("n", len(a)/8*8), a, b)
			got := im.Fn(a, b)
			if want := ref(a, b); got != want {
				t.Fatalf("%s len %d %d: got %d want %d", im.Name, len(a), len(b), got, want)
			}
			r.Out(got)
		}
		for _, n := range check.Lens(330, 511, 512, 513, 1000, 4096) {
			for k := 0; k < 4; k++ {
				a, b := check.Place[byte](k, n), check.Place[byte](k/2, n)
				if k == 3 {
					a, b = check.Off[byte](rng.IntN(64), n), check.Off[byte](rng.IntN(64), n)
				}
				check.Fill(rng, a)
				copy(b, a)
				one(a, b)
				one(a, a)
				m := rng.IntN(n + 1)
				one(a, b[:m]) // a prefix
				one(a[:m], b)
				one(a[:m], a)
				one(a[:0], b)
				if n == 0 {
					continue
				}
				// one bit differs, everything behind it is random
				i := rng.IntN(n)
				check.Fill(rng, b[i:])
				b[i] = a[i] ^ 1<<rng.IntN(8)
				one(a, b)
				one(b, a)
				one(a, b[:i+1+rng.IntN(n-i)])
				one(a[:i+1], b)
				one(a[:i], b)
			}
		}
	})
}

func BenchmarkOpt(b *testing.B) {
	run := func(label string, bytes int, x, y []byte) {
		check.Bench(b, impls, label, bytes, func(fn optFn, N int) {
			for i := 0; i < N; i++ {
				fn(x, y)
			}
		})
	}
	for _, n := range []int{4, 8, 16, 31, 64, 100, 1024, 65536} {
		x, y := check.Off[byte](0, n), check.Off[byte](0, n)
		clear(x)
		clear(y)
		run(fmt.Sprint("equal/n=", n), n, x, y)
	}
	x, y := check.Off[byte](5, 1024), check.Off[byte](24, 1024)
	clear(x)
	clear(y)
	run("unaligned/equal/n=1024", 1024, x, y)
	for _, p := range []int{0, 5, 12, 20, 40, 100, 1000} {
		x, y := check.Off[byte](0, 1024), check.Off[byte](0, 1024)
		clear(x)
		clear(y)
		y[p] = 1
		run(fmt.Sprint("differ at=", p), p+1, x, y)
	}

	// Binary search in sorted keys, the result decides which key is next.
	for _, c := range []struct {
		name               string
		prefix, min, extra int
	}{{"numbers", 0, 8, 1}, {"words", 0, 3, 14}, {"paths", 16, 10, 40}} {
		rng := check.NewRand(3)
		keys := make([][]byte, 1024)
		for i := range keys {
			k := bytes.Repeat([]byte{'p'}, c.prefix)
			for range c.min + rng.IntN(c.extra) {
				k = append(k, "abcdefgh"[rng.IntN(8)])
			}
			keys[i] = k
		}
		probes := append([][]byte(nil), keys...)
		for i := range keys { // insertion sort
			for j := i; j > 0 && bytes.Compare(keys[j-1], keys[j]) > 0; j-- {
				keys[j-1], keys[j] = keys[j], keys[j-1]
			}
		}
		check.Bench(b, impls, "search/"+c.name, 0, func(fn optFn, N int) {
			for i := 0; i < N; {
				p := probes[i/10%1024]
				lo, hi := 0, 1024
				for lo < hi {
					m := (lo + hi) / 2
					if fn(keys[m], p) < 0 {
						lo = m + 1
					} else {
						hi = m
					}
					i++
				}
			}
		})
	}
}
