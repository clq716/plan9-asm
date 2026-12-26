//go:build arm64 || plan9_record

package checksum

import (
	"encoding/binary"
	"fmt"
	"math/bits"
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func(b []byte, initial uint16) uint16

// portOther lists existing arm64 implementations for the benchmarks.
var portOther = map[string]portFn{}

// refSum adds big-endian words and folds the carries, as RFC 1071 describes it.
func refSum(b []byte, initial uint16) uint16 {
	sum := uint64(initial)
	for i, x := range b {
		sum += uint64(x) << (8 * (1 - i%2))
	}
	for sum > 0xffff {
		sum = sum>>16 + sum&0xffff
	}
	return uint16(sum)
}

// refFast adds 64-bit words in one carry chain per 32 bytes.
func refFast(b []byte, initial uint16) uint16 {
	s, c := uint64(bits.ReverseBytes16(initial)), uint64(0)
	carries := uint64(0)
	for ; len(b) >= 32; b = b[32:] {
		s, c = bits.Add64(s, binary.LittleEndian.Uint64(b), 0)
		s, c = bits.Add64(s, binary.LittleEndian.Uint64(b[8:]), c)
		s, c = bits.Add64(s, binary.LittleEndian.Uint64(b[16:]), c)
		s, c = bits.Add64(s, binary.LittleEndian.Uint64(b[24:]), c)
		carries += c
	}
	s, c = bits.Add64(s, carries, 0)
	return refFastTail(b, s+c)
}

func refFastTail(b []byte, s uint64) uint16 {
	var c uint64
	for ; len(b) >= 8; b = b[8:] {
		s, c = bits.Add64(s, binary.LittleEndian.Uint64(b), 0)
		s += c
	}
	if len(b) >= 4 {
		s, c = bits.Add64(s, uint64(binary.LittleEndian.Uint32(b)), 0)
		s += c
		b = b[4:]
	}
	if len(b) >= 2 {
		s, c = bits.Add64(s, uint64(binary.LittleEndian.Uint16(b)), 0)
		s += c
		b = b[2:]
	}
	if len(b) >= 1 {
		s, c = bits.Add64(s, uint64(b[0]), 0)
		s += c
	}
	s = (s + bits.RotateLeft64(s, 32)) >> 32
	w := uint32(s)
	w = (w + bits.RotateLeft32(w, 16)) >> 16
	return bits.ReverseBytes16(uint16(w))
}

func portCheck(t *testing.T, rec *golden.Recorder, im golden.Impl[portFn], n int, b []byte, initial uint16) {
	t.Helper()
	want := refSum(b, initial)
	if got := refFast(b, initial); got != want {
		t.Fatalf("references disagree at n=%d: %#x and %#x", n, got, want)
	}
	c := rec.Case(im.Name, fmt.Sprint("n", n), b, initial)
	got := im.Fn(b, initial)
	if got != want {
		t.Fatalf("%s n=%d initial=%#x: %#x, want %#x", im.Name, n, initial, got, want)
	}
	c.Out(got)
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		for _, n := range golden.Lens(300, 511, 512, 513, 1000, 1500, 4096) {
			for k := 0; k < 9; k++ {
				b := golden.Place[byte](k, n)
				if k >= 6 {
					b = golden.Off[byte](2*k-11, n) // not aligned
				}
				golden.Fill(rng, b)
				initial := uint16(rng.Uint32())
				switch k {
				case 0: // the only sum that is 0
					clear(b)
					initial = 0
				case 1, 2: // carries everywhere; the result is ffff, not 0
					for i := range b {
						b[i] = 0xff
					}
					initial = uint16(-(k & 1))
				case 3: // one byte
					clear(b)
					if n > 0 {
						b[rng.IntN(n)] = byte(rng.Uint32() | 1)
					}
				case 4: // a multiple of ffff that is not 0
					clear(b)
					if n >= 2 {
						i := rng.IntN(n/2) * 2
						b[i], b[i+1] = byte(rng.Uint32()), byte(rng.Uint32())
						initial = ^binary.BigEndian.Uint16(b[i:])
					}
				}
				portCheck(t, rec, im, n, b, initial)
			}
		}
	})
}

// TestLong fills the accumulators with the largest words.
func TestLong(t *testing.T) {
	if testing.Short() {
		t.Skip("slow")
	}
	rec := golden.Open(t, "long")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(2)
		b := make([]byte, 512<<10)
		for i := range b {
			b[i] = 0xff
		}
		for _, n := range []int{len(b), len(b) - 1, len(b) - 100} {
			portCheck(t, rec, im, n, b[:n], uint16(rng.Uint32()))
		}
	})
}

var portSink uint16

func BenchmarkPort(b *testing.B) {
	for _, n := range []int{3, 8, 20, 40, 64, 100, 256, 1500, 8192, 65536} {
		p := make([]byte, n)
		golden.Fill(golden.NewRand(2), p)
		label := fmt.Sprint("n=", n)
		golden.Bench(b, impls, label, n, func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				portSink += fn(p, 0)
			}
		})
		golden.Ref(b, "go", label, n, func(N int) {
			for i := 0; i < N; i++ {
				portSink += refFast(p, 0)
			}
		})
		for who, fn := range portOther {
			golden.Ref(b, who, label, n, func(N int) {
				for i := 0; i < N; i++ {
					portSink += fn(p, 0)
				}
			})
		}
	}
}
