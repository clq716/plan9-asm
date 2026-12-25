package snappy

import (
	"fmt"
	"testing"

	upstream "plan9asm/amd64_arm64_opt/extendMatch/upstream"
	"plan9asm/amd64_arm64_opt/internal/check"
)

type optFn = func(src []byte, i, j int) int

var impls = []check.Impl[optFn]{
	{Name: "official", Fn: check.Cast[optFn](upstream.OfficialExtendMatch)},
	{Name: "opt", Need: "sve", Fn: extendMatch},
}

func ref(src []byte, i, j int) int {
	for j < len(src) && src[i] == src[j] {
		i++
		j++
	}
	return j
}

func TestOpt(t *testing.T) {
	rec := check.Open(t)
	check.Each(t, impls, func(im check.Impl[optFn]) {
		rng := check.NewRand(1) // the same inputs for every implementation
		// n bytes from j on, the first difference at pos (none if pos >= n)
		one := func(n, i, dist, pos, k int) {
			j := i + dist
			src := check.Place[byte](k, j+n)
			check.Fill(rng, src[:j])
			for p := 0; p < n; p++ {
				src[j+p] = src[i+p]
				if p == pos {
					src[j+p] ^= byte(1 + rng.IntN(255))
				}
			}
			c := rec.Case(im.Name, fmt.Sprint("n", n), src, i, j)
			got := im.Fn(src, i, j)
			if want := ref(src, i, j); got != want {
				t.Fatalf("%s len=%d i=%d j=%d pos=%d: got %d want %d", im.Name, len(src), i, j, pos, got, want)
			}
			c.Out(got)
		}
		k := 0
		for n := 0; n <= 70; n++ {
			for pos := 0; pos <= n; pos += 1 + n/40 {
				one(n, k%3, 1+k%37, pos, k)
				k++
			}
		}
		for _, n := range []int{127, 128, 129, 159, 160, 161, 191, 192, 193, 223, 255, 256, 257, 288, 300, 511, 512, 513, 1000} {
			for j := 0; j < 24; j++ {
				one(n, k%5, 1+rng.IntN(200), rng.IntN(n+n/8), k)
				k++
			}
			one(n, 0, 1, n-1, k)
			one(n, 3, 40, n, k+1)
			one(n, 0, 8, n, k+2)
		}
	})
}

func BenchmarkOpt(b *testing.B) {
	rng := check.NewRand(5)
	src := make([]byte, 1<<16)
	for _, n := range []int{4, 12, 40, 100, 300, 1008} {
		check.Bench(b, impls, fmt.Sprint("equal=", n), n, func(fn optFn, N int) {
			for i := 0; i < N; i++ {
				fn(src[:16+n], 0, 16)
			}
		})
	}
	// A compressor's walk: random lengths, and the next match starts where the last one ended.
	for _, mean := range []int{2, 5, 12, 25, 40, 80} {
		data := make([]byte, 1<<12, 1<<18) // zeros, where the candidates are
		calls := 0
		for len(data) < 1<<17 {
			for rng.IntN(mean+1) != 0 {
				data = append(data, 0)
			}
			data = append(data, 1)
			calls++
		}
		end := len(data)
		data = append(data, make([]byte, 1000)...)
		check.Bench(b, impls, fmt.Sprint("walk mean=", mean), end/calls, func(fn optFn, N int) {
			p := 1 << 12
			for i := 0; i < N; i++ {
				p = fn(data, 0, p) + 1
				if p >= end {
					p = 1 << 12
				}
			}
		})
	}
}
