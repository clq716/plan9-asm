package bytealg

import (
	"bytes"
	"fmt"
	"testing"
	"unsafe"

	"plan9asm/amd64_arm64_opt/IndexByteString/linux_cloudflare_go/upstream"
	"plan9asm/amd64_arm64_opt/internal/check"
)

type optFn = func(s string, c byte) int

var impls = []check.Impl[optFn]{
	{Name: "official", Fn: check.Cast[optFn](bytealg.OfficialIndexByteString)},
	{Name: "opt", Need: "sve", Fn: IndexByteString},
}

// str returns a string that shares the memory of b
func str(b []byte) string { return unsafe.String(unsafe.SliceData(b), len(b)) }

func ref(b []byte, c byte) int {
	for i, x := range b {
		if x == c {
			return i
		}
	}
	return -1
}

func TestOpt(t *testing.T) {
	rec := check.Open(t)
	check.Each(t, impls, func(im check.Impl[optFn]) {
		rng := check.NewRand(1) // the same inputs for every implementation
		one := func(b []byte, c byte) {
			r := rec.Case(im.Name, fmt.Sprint("n", len(b)/8*8), b, c)
			got := im.Fn(str(b), c)
			if want := ref(b, c); got != want {
				t.Fatalf("%s n=%d: got %d want %d", im.Name, len(b), got, want)
			}
			r.Out(got)
		}
		for _, n := range check.Lens(330, 511, 512, 513, 1000, 4096) {
			for k := 0; k < 4; k++ {
				b := check.Place[byte](k, n)
				if k > 1 {
					b = check.Off[byte](rng.IntN(64), n) // the needle is next to the buffer
				}
				c := byte(rng.Uint32())
				if k == 1 {
					c = 0
				}
				for i := range b {
					b[i] = c + 1 + byte(rng.IntN(255))
				}
				if k > 1 {
					one(b, 0xc3) // equal to the guard bytes on both sides
					for i := range b {
						b[i] = c + 1 + byte(rng.IntN(255))
					}
				}
				one(b, c)
				if n == 0 {
					continue
				}
				i := rng.IntN(n)
				b[i] = c
				one(b, c) // one match
				for j := i + 1; j < n; j += 1 + rng.IntN(9) {
					b[j] = c
				}
				one(b, c) // the first of several
				b[0] = c
				one(b, c)
			}
		}
	})
}

func BenchmarkOpt(b *testing.B) {
	run := func(label string, bytes, pos int, s []byte) {
		for i := range s {
			s[i] = 'x'
		}
		if pos >= 0 {
			s[pos] = 'A'
		}
		check.Bench(b, impls, label, bytes, func(fn optFn, N int) {
			s := str(s)
			for i := 0; i < N; i++ {
				fn(s, 'A')
			}
		})
	}
	for _, n := range []int{0, 5, 16, 32, 64, 100, 1000, 4096, 65536} {
		run(fmt.Sprint("none/n=", n), n, -1, check.Off[byte](0, n))
	}
	for _, p := range []int{0, 5, 20, 40, 100, 200, 1000, 4000} {
		run(fmt.Sprint("at=", p), p+1, p, check.Off[byte](0, 4096))
		if p == 20 || p == 100 || p == 4000 {
			run(fmt.Sprint("unaligned/at=", p), p+1, p, check.Off[byte](7, 4096))
		}
	}
	for _, m := range []int{16, 80} { // split a text into lines of 0..m bytes, each result is needed for the next call
		rng := check.NewRand(3)
		text := bytes.Repeat([]byte{'x'}, 32768)
		lines := 0
		for i := rng.IntN(m); i < len(text); i += 1 + rng.IntN(m) {
			text[i] = '\n'
			lines++
		}
		text[len(text)-1] = '\n'
		check.Bench(b, impls, fmt.Sprint("lines/0..", m), m/2, func(fn optFn, N int) {
			text := str(text)
			for i, rest := 0, text; i < N; i++ {
				rest = rest[fn(rest, '\n')+1:]
				if len(rest) == 0 {
					rest = text
				}
			}
		})
	}
}
