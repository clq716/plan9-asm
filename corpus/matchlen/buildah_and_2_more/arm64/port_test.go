//go:build arm64 || plan9_record

// Origin: refFast from klauspost/compress, zstd/matchlen_generic.go (BSD-3-Clause).

package zstd

import (
	"encoding/binary"
	"fmt"
	"math/bits"
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func(a []byte, b []byte) int

func refMatchLen(a, b []byte) int {
	for i := range a {
		if a[i] != b[i] {
			return i
		}
	}
	return len(a)
}

// refFast is the word-at-a-time version that the pure Go fallback of
// klauspost/compress uses. It is the baseline of the benchmark.
func refFast(a, b []byte) (n int) {
	b = b[:len(a)]
	for ; len(a) >= 8 && len(b) >= 8; a, b = a[8:], b[8:] {
		if d := binary.LittleEndian.Uint64(a) ^ binary.LittleEndian.Uint64(b); d != 0 {
			return n + bits.TrailingZeros64(d)>>3
		}
		n += 8
	}
	for i := range a {
		if a[i] != b[i] {
			break
		}
		n++
	}
	return n
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		period := 0 // > 0: the data repeats, so that a vector equals its neighbours
		check := func(k, n, extra, pos int, more bool) {
			a, b := golden.Place[byte](k, n), golden.Place[byte](k+k/2, n+extra)
			golden.Fill(rng, a)
			golden.Fill(rng, b)
			for i := period; period > 0 && i < n; i++ {
				a[i] = a[i-period]
			}
			copy(b, a)
			if pos < n {
				d := b
				if pos&2 != 0 {
					d = a
				}
				d[pos] ^= 1 << rng.IntN(8) // a single bit
				for i := pos + 1; more && i < n; i++ {
					b[i] = byte(rng.Uint32()) // more differences behind the first one
				}
			}
			want := refMatchLen(a, b)
			if want != min(pos, n) || refFast(a, b) != want {
				t.Fatalf("reference: %d, want %d", want, min(pos, n))
			}
			c := rec.Case(im.Name, fmt.Sprint("n", n), a, b)
			got := im.Fn(a, b)
			if got != want {
				t.Fatalf("%s n=%d pos=%d k=%d: got %d, want %d", im.Name, n, pos, k, got, want)
			}
			c.Out(got)
		}
		for _, n := range golden.Lens(200, 255, 256, 257, 1000, 4096) {
			for k := 0; k < 4; k++ {
				check(k, n, k*k, n, false) // equal; b is sometimes longer
				if n > 0 {
					check(k, n, k*k, rng.IntN(n), k&1 == 0)
					check(k, n, 0, n-1-rng.IntN(min(n, 9)), true)
				}
			}
		}
		for _, n := range []int{7, 8, 15, 16, 31, 33, 64, 65, 130, 200, 300} { // every position
			for pos := 0; pos < n; pos++ {
				check(pos, n, 0, pos, pos&2 == 0)
			}
		}
		for pos := 0; pos < 700; pos += 1 + rng.IntN(5) {
			period = 1 + pos&1*31
			check(pos/2, 700, 0, pos, false)
		}
	})
}

// BenchmarkPort measures what callers get, not the bare assembly kernel.
func BenchmarkPort(b *testing.B) {
	run := func(label string, bytes int, x, y [][]byte) {
		golden.Bench(b, impls[:1], label, bytes, func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				fn(x[i%len(x)], y[i%len(y)])
			}
		})
		golden.Ref(b, "go", label, bytes, func(N int) {
			for i := 0; i < N; i++ {
				refFast(x[i%len(x)], y[i%len(y)])
			}
		})
	}
	rng := golden.NewRand(2)
	// many matches of random length in a long buffer, as in a compressor
	for _, m := range []int{4, 8, 24, 100} {
		buf := make([]byte, 1<<16)
		golden.Fill(rng, buf)
		other := append([]byte(nil), buf...)
		x, y := make([][]byte, 1<<15), make([][]byte, 1<<15)
		for i := 0; i < len(buf); i += 1 + rng.IntN(2*m) {
			other[i] ^= 0x10
		}
		for i := range x {
			o := rng.IntN(len(buf) - 1000)
			x[i], y[i] = buf[o:], other[o:]
		}
		run(fmt.Sprint("match=", m), m, x, y)
	}
	for _, n := range []int{8, 16, 64, 1024, 65536} {
		x, y := make([]byte, n), make([]byte, n)
		run(fmt.Sprint("n=", n), n, [][]byte{x}, [][]byte{y})
	}
}
