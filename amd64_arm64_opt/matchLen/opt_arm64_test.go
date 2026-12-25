package s2

import (
	"fmt"
	"testing"

	"plan9asm/amd64_arm64_opt/internal/check"
	upstream "plan9asm/amd64_arm64_opt/matchLen/upstream"
)

type optFn = func(a []byte, b []byte) int

var impls = []check.Impl[optFn]{
	{Name: "official", Fn: check.Cast[optFn](upstream.OfficialMatchLen)},
	{Name: "opt", Need: "sve", Fn: matchLen},
}

func ref(a, b []byte) int {
	for i := range a {
		if a[i] != b[i] {
			return i
		}
	}
	return len(a)
}

func TestOpt(t *testing.T) {
	rec := check.Open(t)
	check.Each(t, impls, func(im check.Impl[optFn]) {
		rng := check.NewRand(1) // the same inputs for every implementation
		one := func(n, extra, pos, k int) {
			a, b := check.Place[byte](k, n), check.Place[byte](k/2, n+extra)
			check.Fill(rng, a)
			copy(b, a)
			check.Fill(rng, b[n:])
			if pos < n {
				b[pos] ^= byte(1 + rng.IntN(255))
				for i := pos + 1; i < n; i++ {
					if rng.IntN(4) == 0 {
						b[i] ^= byte(rng.IntN(256))
					}
				}
			}
			c := rec.Case(im.Name, fmt.Sprint("n", n), a, b)
			got := im.Fn(a, b)
			if want := ref(a, b); got != want {
				t.Fatalf("%s n=%d pos=%d: got %d want %d", im.Name, n, pos, got, want)
			}
			c.Out(got)
		}
		k := 0
		for n := 0; n <= 100; n++ {
			for pos := 0; pos <= n; pos += 1 + n/40 {
				one(n, k%3, pos, k)
				k++
			}
		}
		for _, n := range []int{127, 128, 129, 159, 160, 161, 191, 192, 193, 223, 255, 256, 257, 288, 300, 511, 512, 513, 1000} {
			for j := 0; j < 24; j++ {
				one(n, k%3, rng.IntN(n+n/8), k)
				k++
			}
			one(n, 0, n-1, k)
			one(n, 0, n, k+1)
			one(n, 0, n, k+2)
		}
	})
}

func BenchmarkOpt(b *testing.B) {
	rng := check.NewRand(5)
	src := make([]byte, 1<<16)
	for _, n := range []int{4, 12, 40, 100, 300, 1008} {
		check.Bench(b, impls, fmt.Sprint("equal=", n), n, func(fn optFn, N int) {
			for i := 0; i < N; i++ {
				fn(src[16:16+n], src)
			}
		})
	}
	// A compressor's walk: random lengths, and the next match starts where the last one ended.
	zero := make([]byte, 1<<16)
	for _, mean := range []int{2, 5, 12, 25, 40, 80} {
		data := make([]byte, 0, 1<<18)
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
			p := 0
			for i := 0; i < N; i++ {
				p += fn(data[p:p+1000], zero) + 1
				if p >= end {
					p = 0
				}
			}
		})
	}
}
