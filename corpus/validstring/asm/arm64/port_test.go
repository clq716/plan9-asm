//go:build arm64 || plan9_record

package ascii

import (
	"encoding/binary"
	"fmt"
	"testing"
	"unsafe"

	"plan9asm/internal/golden"
)

type portFn = func(s string) bool

func refValidString(s string) bool {
	for i := 0; i < len(s); i++ {
		if c := s[i]; c >= 0x80 {
			return false
		}
	}
	return true
}

// refFast is the best plain Go version, eight bytes at a time.
func refFast(s string) bool {
	const lsb = 0x0101010101010101
	for ; len(s) >= 8; s = s[8:] {
		if binary.LittleEndian.Uint64(unsafe.Slice(unsafe.StringData(s), 8))&(lsb<<7) != 0 {
			return false
		}
	}
	return refValidString(s)
}

const portLo, portHi = 0, 0x7f // the valid bytes

func portString(b []byte) string { return unsafe.String(unsafe.SliceData(b), len(b)) }

func portCheck(t *testing.T, rec *golden.Recorder, im golden.Impl[portFn], group string, x []byte) bool {
	t.Helper()
	s := portString(x)
	want := refValidString(s)
	c := rec.Case(im.Name, group, x)
	got := im.Fn(s)
	if got != want {
		t.Fatalf("%s %s: got %v want %v for %x", im.Name, group, got, want, x)
	}
	c.Out(got)
	return got
}

// TestPort uses every length, with valid bytes only, with one invalid byte at a
// random place and with random bytes.
func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		for _, n := range golden.Lens(300, 383, 384, 385, 511, 512, 513, 1000, 4097) {
			for k := 0; k < 8; k++ {
				x := golden.Place[byte](k, n)
				golden.Fill(rng, x)
				if k < 7 {
					for i := range x {
						x[i] = portLo + x[i]%(portHi-portLo+1)
						if k < 2 { // only the two limits
							x[i] = [2]byte{portLo, portHi}[x[i]&1]
						}
					}
				}
				if k >= 4 && n > 0 {
					for x[rng.IntN(n)] = byte(rng.Uint32()); refFast(portString(x)); {
						x[rng.IntN(n)] = byte(rng.Uint32())
					}
				}
				portCheck(t, rec, im, fmt.Sprint("n", n), x)
			}
		}
	})
}

// TestPortPosition puts the only invalid byte at every position.
func TestPortPosition(t *testing.T) {
	rec := golden.Open(t, "position")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		bad := []byte{0x80, 0xff, 0xc3}
		for _, n := range []int{1, 2, 3, 4, 7, 8, 9, 15, 16, 17, 31, 32, 33, 64, 100, 127, 128, 191, 260, 530} {
			x := golden.Place[byte](n, n)
			for i := range x {
				x[i] = byte(portLo + i%(portHi-portLo+1))
			}
			for pos := range x {
				old := x[pos]
				x[pos] = bad[pos%len(bad)]
				if portCheck(t, rec, im, fmt.Sprint("n", n), x) {
					t.Fatal("the invalid byte was missed")
				}
				x[pos] = old
			}
		}
	})
}

// TestPortValue runs through all byte values, also as the content of the whole string.
func TestPortValue(t *testing.T) {
	rec := golden.Open(t, "value")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		for v := 0; v < 256; v++ {
			for _, n := range []int{1, 3, 6, 12, 24, 48, 96, 150, 288} {
				one, all := golden.Place[byte](v, n), golden.Place[byte](v+1, n)
				for i := range one {
					one[i], all[i] = 'x', byte(v)
				}
				one[(v*7)%n] = byte(v)
				portCheck(t, rec, im, fmt.Sprint("v", v/16), one)
				portCheck(t, rec, im, fmt.Sprint("v", v/16), all)
			}
		}
	})
}

var portSink int

func BenchmarkPort(b *testing.B) {
	for _, n := range []int{8, 24, 100, 1024, 65536} {
		x := make([]byte, n)
		for i := range x {
			x[i] = byte(portLo + i%(portHi-portLo+1))
		}
		s := string(x)
		label := fmt.Sprint("n=", n)
		golden.Bench(b, impls, label, n, func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				if fn(s) {
					portSink++
				}
			}
		})
		golden.Ref(b, "go", label, n, func(N int) {
			for i := 0; i < N; i++ {
				if refFast(s) {
					portSink++
				}
			}
		})
	}
}
