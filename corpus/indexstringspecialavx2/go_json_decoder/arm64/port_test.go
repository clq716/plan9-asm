//go:build arm64 || plan9_record

package decoder

import (
	"fmt"
	"testing"
	"unsafe"

	"plan9asm/internal/golden"
)

type portFn = func(p unsafe.Pointer, n int) (index int, high uint64)

func refSpecial(c byte) bool { return c == '"' || c == '\\' || c < 0x20 }

func refIndexStringSpecial(x []byte) (index int, high bool) {
	for i, c := range x {
		if refSpecial(c) {
			return i, high
		}
		if c >= 0x80 {
			high = true
		}
	}
	return len(x), high
}

func portCheck(t *testing.T, rec *golden.Recorder, im golden.Impl[portFn], group string, x []byte) {
	t.Helper()
	want, wantHigh := refIndexStringSpecial(x)
	c := rec.Case(im.Name, group, x)
	got, high := im.Fn(unsafe.Pointer(unsafe.SliceData(x)), len(x))
	if got != want || (high != 0) != wantHigh {
		t.Fatalf("%s %s: got %d, %x want %d, %v for %x", im.Name, group, got, high, want, wantHigh, x)
	}
	c.Out(got, high != 0) // the value of high is not part of the contract
}

func portFill(x []byte, ascii bool, rnd func() uint32) {
	for i := range x {
		for x[i] = byte(rnd()); refSpecial(x[i]) || ascii && x[i] >= 0x80; {
			x[i] = byte(rnd())
		}
	}
}

func portSpecial(r uint32) byte {
	if r&3 == 0 {
		return byte(r >> 8 & 0x1f)
	}
	return "\"\\\x1f"[r%3]
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		for _, n := range golden.Lens(300, 383, 384, 385, 512, 1000)[32:] {
			for k := 0; k < 8; k++ {
				x := golden.Place[byte](k, n)
				portFill(x, k < 6, rng.Uint32)
				if k >= 2 { // the first special byte, more of them after it
					pos := rng.IntN(n)
					x[pos] = portSpecial(rng.Uint32())
					for i := pos + 1; i < n; i += 1 + rng.IntN(40) {
						x[i] = byte(rng.Uint32())
					}
					if k == 3 || k == 4 { // a high byte somewhere
						x[rng.IntN(n)] = byte(rng.Uint32()) | 0x80
					}
				}
				portCheck(t, rec, im, fmt.Sprint("n", n), x)
			}
		}
	})
}

// TestPortPosition puts the first special byte at every position, with no high
// byte, and with one directly before or after it or at the start.
func TestPortPosition(t *testing.T) {
	rec := golden.Open(t, "position")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		for _, n := range []int{32, 33, 50, 64, 100, 127, 128, 191, 260} {
			for pos := 0; pos < n; pos++ {
				for k := 0; k < 4; k++ {
					x := golden.Place[byte](k, n)
					for i := range x {
						x[i] = '#'
					}
					high := []int{-1, pos - 1, pos + 1, 0}[k]
					if high >= 0 && high < n {
						x[high] = 0x80
					}
					x[pos] = "\"\\\x00\x1f\x02"[pos%5]
					portCheck(t, rec, im, fmt.Sprint("n", n), x)
				}
			}
		}
	})
}

// TestPortValue runs through all byte values.
func TestPortValue(t *testing.T) {
	rec := golden.Open(t, "value")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		for v := 0; v < 256; v++ {
			for _, n := range []int{37, 150, 256} {
				one, all := golden.Place[byte](v, n), golden.Place[byte](v+1, n)
				for i := range one {
					one[i], all[i] = 'x', byte(v)
				}
				one[v*7%n] = byte(v)
				portCheck(t, rec, im, fmt.Sprint("v", v/16), one)
				portCheck(t, rec, im, fmt.Sprint("v", v/16), all)
			}
		}
	})
}

var portSink int

func BenchmarkPort(b *testing.B) {
	table := [256]bool{}
	for i := range table {
		table[i] = refSpecial(byte(i))
	}
	index := func(x []byte) (int, uint64) {
		high := byte(0)
		for i, c := range x {
			if table[c] {
				return i, uint64(high & 0x80)
			}
			high |= c
		}
		return len(x), uint64(high & 0x80)
	}
	bench := func(label string, x [][]byte, n int) {
		mask := len(x) - 1
		golden.Bench(b, impls, label, n, func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				s := x[i&mask]
				j, h := fn(unsafe.Pointer(&s[0]), len(s))
				portSink += j + int(h)
			}
		})
		golden.Ref(b, "go", label, n, func(N int) {
			for i := 0; i < N; i++ {
				j, h := index(x[i&mask])
				portSink += j + int(h)
			}
		})
	}
	rng := golden.NewRand(1)
	for _, n := range []int{32, 100, 1024, 65536} {
		x := make([]byte, n)
		portFill(x, true, rng.Uint32)
		x[n-1] = '"'
		bench(fmt.Sprint("n=", n), [][]byte{x}, n)
	}
	// strings of up to 32 or 128 bytes in a longer text, as the decoder sees them
	text := make([]byte, 1<<20)
	portFill(text, true, rng.Uint32)
	for _, limit := range []int{128, 32} {
		many := make([][]byte, 4096)
		for i := range many {
			at := i * 256
			text[at+rng.IntN(limit)] = '"'
			many[i] = text[at : at+256]
		}
		bench(fmt.Sprint("random=", limit), many, limit/2)
	}
}
