//go:build arm64 || plan9_record

// Origin: refFast from segmentio/asm, ascii/equal_fold_default.go (MIT-0).

package ascii

import (
	"fmt"
	"strings"
	"testing"
	"unsafe"

	"plan9asm/internal/golden"
)

type portFn = func(a string, b string) bool

func refLower(c byte) byte {
	if 'A' <= c && c <= 'Z' {
		c += 'a' - 'A'
	}
	return c
}

func refEqualFoldString(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := 0; i < len(a); i++ {
		if refLower(a[i]) != refLower(b[i]) {
			return false
		}
	}
	return true
}

var portLower = func() (t [256]byte) {
	for i := range t {
		t[i] = refLower(byte(i))
	}
	return t
}()

// refFast is the plain Go version of the original project, with a table.
func refFast(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	var d byte
	for ; len(a) >= 8 && len(b) >= 8; a, b = a[8:], b[8:] {
		d |= portLower[a[0]] ^ portLower[b[0]] | portLower[a[1]] ^ portLower[b[1]]
		d |= portLower[a[2]] ^ portLower[b[2]] | portLower[a[3]] ^ portLower[b[3]]
		d |= portLower[a[4]] ^ portLower[b[4]] | portLower[a[5]] ^ portLower[b[5]]
		d |= portLower[a[6]] ^ portLower[b[6]] | portLower[a[7]] ^ portLower[b[7]]
		if d != 0 {
			return false
		}
	}
	for i := 0; i < len(a) && i < len(b); i++ {
		d |= portLower[a[i]] ^ portLower[b[i]]
	}
	return d == 0
}

func portString(b []byte) string { return unsafe.String(unsafe.SliceData(b), len(b)) }

func portCheck(t *testing.T, rec *golden.Recorder, im golden.Impl[portFn], group string, x, y []byte) bool {
	t.Helper()
	a, b := portString(x), portString(y)
	want := refEqualFoldString(a, b)
	c := rec.Case(im.Name, group, x, y)
	got := im.Fn(a, b)
	if got != want {
		t.Fatalf("%s %s: got %v want %v for\n%x\n%x", im.Name, group, got, want, x, y)
	}
	c.Out(got)
	return got
}

// flipCase toggles the case of about half of the letters of x.
func flipCase(x []byte, bits uint64) {
	for i, c := range x {
		if l := c | 0x20; 'a' <= l && l <= 'z' && bits>>(uint(i*7)%64)&1 != 0 {
			x[i] ^= 0x20
		}
	}
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		for _, n := range golden.Lens(200, 255, 256, 257, 300, 383, 384, 385, 1000) {
			for k := 0; k < 8; k++ {
				x, y := golden.Place[byte](k, n), golden.Place[byte](k/2, n)
				golden.Fill(rng, x)
				if k >= 4 { // letters and their neighbours
					for i := range x {
						x[i] = "@AZ[`az{MNno\xc1\xe1\x00 "[x[i]&15]
					}
				}
				copy(y, x)
				flipCase(y, rng.Uint64())
				if n > 0 {
					i := rng.IntN(n)
					switch k {
					case 3, 7: // one byte differs somehow
						y[i] = byte(rng.Uint32())
					case 2, 6: // one bit differs
						y[i] ^= 1 << rng.IntN(8)
					}
				}
				portCheck(t, rec, im, fmt.Sprint("n", n), x, y)
			}
		}
	})
}

// TestPortPosition lets the strings differ in one bit of one byte, at every position.
func TestPortPosition(t *testing.T) {
	rec := golden.Open(t, "position")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		for _, n := range []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 15, 16, 17, 31, 32, 33, 63, 64, 100, 127, 130, 191, 260} {
			x, y := golden.Place[byte](n, n), golden.Place[byte](n+1, n)
			for i := range x {
				x[i] = "aZ1{Qz"[i%6]
				y[i] = "AZ1{qz"[i%6]
			}
			if !portCheck(t, rec, im, fmt.Sprint("n", n), x, y) {
				t.Fatal("equal strings were taken as different")
			}
			for pos := range x {
				old := y[pos]
				y[pos] ^= 1 << (pos % 5)
				if portCheck(t, rec, im, fmt.Sprint("n", n), x, y) {
					t.Fatal("the difference was missed")
				}
				y[pos] = old
			}
			if n > 1 { // the lengths differ
				portCheck(t, rec, im, "short", x, y[:n-1])
				portCheck(t, rec, im, "short", x[:n-1], y)
				portCheck(t, rec, im, "short", x[:0], y)
			}
		}
	})
}

// TestPortPairs combines all byte values with the differences that matter, in the vector loop and in the tail.
func TestPortPairs(t *testing.T) {
	rec := golden.Open(t, "pairs")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		for v := 0; v < 256; v++ {
			for _, d := range []byte{0x20, 0, 0x21, 0x60, 0xa0, 0x30, 0x28, 0x24, 0x22, 1, 2, 4, 8, 0x10, 0x40, 0x80, 0xff, 0xdf} {
				for _, n := range []int{7, 20, 40, 150} {
					x, y := golden.Place[byte](v, n), golden.Place[byte](v+1, n)
					for i := range x {
						x[i], y[i] = 'k', 'K'
					}
					i := (v + int(d)) % n
					x[i], y[i] = byte(v), byte(v)^d
					portCheck(t, rec, im, fmt.Sprint("v", v/16), x, y)
				}
			}
		}
	})
}

var portSink int

func BenchmarkPort(b *testing.B) {
	for _, n := range []int{8, 24, 100, 1024, 65536} {
		x := strings.Repeat("Content-Type: Text/HTML;", n/24+1)[:n]
		y := strings.ToLower(x)
		label := fmt.Sprint("n=", n)
		golden.Bench(b, impls, label, n, func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				if fn(x, y) {
					portSink++
				}
			}
		})
		golden.Ref(b, "go", label, n, func(N int) {
			for i := 0; i < N; i++ {
				if refFast(x, y) {
					portSink++
				}
			}
		})
		golden.Ref(b, "std", label, n, func(N int) {
			for i := 0; i < N; i++ {
				if strings.EqualFold(x, y) {
					portSink++
				}
			}
		})
	}
}
