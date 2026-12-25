package s2

import (
	"fmt"
	"testing"

	upstream "plan9asm/amd64_arm64_opt/emitLiteral/upstream"
	"plan9asm/amd64_arm64_opt/internal/check"
)

type optFn = func(dst []byte, lit []byte) int

var impls = []check.Impl[optFn]{
	{Name: "official", Fn: check.Cast[optFn](upstream.OfficialEmitLiteral)},
	{Name: "opt", Need: "sve", Fn: emitLiteral},
}

// tag returns the bytes in front of n literals.
func tag(n int) []byte {
	m := n - 1
	switch {
	case n == 0:
		return nil
	case m < 60:
		return []byte{byte(m << 2)}
	case m < 1<<8:
		return []byte{60 << 2, byte(m)}
	case m < 1<<16:
		return []byte{61 << 2, byte(m), byte(m >> 8)}
	case m < 1<<24:
		return []byte{62 << 2, byte(m), byte(m >> 8), byte(m >> 16)}
	}
	return []byte{63 << 2, byte(m), byte(m >> 8), byte(m >> 16), byte(m >> 24)}
}

func TestOpt(t *testing.T) {
	rec := check.Open(t)
	check.Each(t, impls, func(im check.Impl[optFn]) {
		rng := check.NewRand(1) // the same inputs for every implementation
		one := func(n, k int) {
			want := tag(n)
			lit := check.Place[byte](k/2, n)
			check.Fill(rng, lit)
			dst := check.Place[byte](k, n+len(want))
			c := rec.Case(im.Name, fmt.Sprint("n", n), lit)
			got := im.Fn(dst, lit)
			want = append(want, lit...)
			if d := check.Diff(dst, want); d != "" || got != len(want) {
				t.Fatalf("%s n=%d: returned %d want %d, %s", im.Name, n, got, len(want), d)
			}
			c.Out(dst, got)
		}
		for n := 0; n <= 330; n++ {
			for k := 0; k < 4; k++ {
				one(n, k)
			}
		}
		for i, n := range []int{511, 512, 513, 1024, 2175, 2176, 2300, 4097, 65535, 65536, 65537, 70001} {
			one(n, i)
			one(n, i+1)
		}
	})
}

// A tag with four length bytes takes more than 16 MB of literals.
func TestLarge(t *testing.T) {
	const n = 1<<24 + 77
	lit := make([]byte, n)
	for i := 0; i < n; i += 251 {
		lit[i] = byte(i >> 7)
	}
	rec := check.Open(t)
	check.Each(t, impls, func(im check.Impl[optFn]) {
		for _, n := range []int{1<<24 + 1, 1 << 24, 1<<24 - 1, n} {
			dst := make([]byte, n+6)
			c := rec.Case(im.Name, fmt.Sprint("n", n), n)
			got := im.Fn(dst, lit[:n])
			want := tag(n)
			if string(dst[:len(want)]) != string(want) || string(dst[len(want):len(want)+n]) != string(lit[:n]) || got != len(want)+n {
				t.Fatalf("%s n=%d: returned %d", im.Name, n, got)
			}
			c.Out(got, dst[:8], dst[n+3:])
			if testing.Short() {
				break
			}
		}
	})
}

func BenchmarkOpt(b *testing.B) {
	src, dst := make([]byte, 1<<17), make([]byte, 1<<17)
	for _, n := range []int{4, 12, 24, 50, 100, 200, 1024, 8192} {
		check.Bench(b, impls, fmt.Sprint("n=", n), n, func(fn optFn, N int) {
			for i := 0; i < N; i++ {
				fn(dst, src[:n])
			}
		})
	}
	// Literal runs between two matches, the output is appended as in the compressor.
	for _, mean := range []int{4, 10, 25} {
		rng := check.NewRand(5)
		var end []int
		p := 0
		for len(end) < 8192 && p < 1<<16 {
			p++
			for rng.IntN(mean) != 0 {
				p++
			}
			end = append(end, p)
		}
		check.Bench(b, impls, fmt.Sprint("append mean=", mean), p/len(end), func(fn optFn, N int) {
			k, s, d := 0, 0, 0
			for i := 0; i < N; i++ {
				if k == len(end) {
					k, s, d = 0, 0, 0
				}
				d += fn(dst[d:], src[s:end[k]])
				s = end[k]
				k++
			}
		})
	}
}
