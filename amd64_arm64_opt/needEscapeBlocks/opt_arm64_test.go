package log

import (
	"fmt"
	"strings"
	"testing"
	"unsafe"

	"plan9asm/amd64_arm64_opt/internal/check"
	upstream "plan9asm/amd64_arm64_opt/needEscapeBlocks/upstream"
)

type optFn = func(b string) bool

var impls = []check.Impl[optFn]{
	{Name: "official", Fn: check.Cast[optFn](upstream.OfficialNeedEscapeBlocks)},
	{Name: "opt", Fn: needEscapeBlocks},
}

func special(c byte) bool { return c < 32 || c == '"' || c == '\'' || c == '<' || c == '\\' }

func TestOpt(t *testing.T) {
	var plain []byte
	for c := range 256 {
		if !special(byte(c)) {
			plain = append(plain, byte(c))
		}
	}
	rec := check.Open(t)
	check.Each(t, impls, func(im check.Impl[optFn]) {
		rng := check.NewRand(1) // the same inputs for every implementation
		one := func(b []byte, want bool) {
			r := rec.Case(im.Name, fmt.Sprint("n", len(b)), b)
			got := im.Fn(unsafe.String(&b[0], len(b)))
			if got != want {
				t.Fatalf("%s %q: got %v want %v", im.Name, b, got, want)
			}
			r.Out(got)
		}
		fill := func(b []byte) { // every byte that needs no escape, in every lane
			for i := range b {
				b[i] = plain[rng.IntN(len(plain))]
			}
		}
		// every byte value in every lane of the first four vectors
		b := check.Buf[byte](64)
		for c := range 256 {
			for k := 0; k < 4; k++ {
				fill(b)
				b[(c+k*17)%64] = byte(c)
				one(b, special(byte(c)))
			}
		}
		for n := 16; n <= 400; n += 16 {
			for k := 0; k < 4; k++ {
				b := check.Place[byte](k, n)
				if k > 1 {
					b = check.Off[byte](rng.IntN(64), n)
				}
				fill(b)
				one(b, false)
				for range 6 { // one byte at a random position, and at both ends
					i := rng.IntN(n)
					switch rng.IntN(4) {
					case 0:
						i = 0
					case 1:
						i = n - 1
					}
					old := b[i]
					b[i] = "\x00\x1f\"'<\\\n\x10"[rng.IntN(8)]
					one(b, true)
					b[i] = old
				}
			}
		}
	})
}

func BenchmarkOpt(b *testing.B) {
	text := strings.Repeat("GET /api/v1/users?id=1234 HTTP/1.1 200 (12.5 ms) ", 100)
	for _, n := range []int{16, 32, 48, 64, 128, 256, 1024, 4096} {
		s := text[:n]
		check.Bench(b, impls, fmt.Sprint("n=", n), n, func(fn optFn, N int) {
			for i := 0; i < N; i++ {
				fn(s)
			}
		})
	}
	rng := check.NewRand(3)
	lens := make([]int, 16384)
	for i := range lens {
		lens[i] = 16 + rng.IntN(10)*16
	}
	check.Bench(b, impls, "n=16..160", 88, func(fn optFn, N int) {
		for i := 0; i < N; i++ {
			fn(text[:lens[i%16384]])
		}
	})
}
