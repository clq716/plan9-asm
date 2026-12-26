//go:build arm64 || plan9_record

package tschecksum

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

// goSum adds 64-bit words, the carries of all steps separately, and folds once.
func goSum(b []byte, initial uint16) uint16 {
	var over, c uint64
	sum := uint64(bits.ReverseBytes16(initial))
	for len(b) >= 32 {
		sum, c = bits.Add64(sum, binary.LittleEndian.Uint64(b), 0)
		sum, c = bits.Add64(sum, binary.LittleEndian.Uint64(b[8:]), c)
		sum, c = bits.Add64(sum, binary.LittleEndian.Uint64(b[16:]), c)
		sum, c = bits.Add64(sum, binary.LittleEndian.Uint64(b[24:]), c)
		over += c
		b = b[32:]
	}
	for len(b) >= 8 {
		sum, c = bits.Add64(sum, binary.LittleEndian.Uint64(b), 0)
		over += c
		b = b[8:]
	}
	// The rest is one word of up to 7 bytes, read as two parts that overlap.
	var rest uint64
	if n := len(b); n >= 4 {
		high := binary.LittleEndian.Uint32(b[n-4:])
		rest = uint64(binary.LittleEndian.Uint32(b)) | uint64(high)<<(8*uint(n-4)&63)
	} else if n > 0 {
		rest = uint64(b[0]) | uint64(b[n/2])<<(n/2*8&63) | uint64(b[n-1])<<((n-1)*8&63)
	}
	sum, c = bits.Add64(sum, rest, 0)
	sum, c = bits.Add64(sum, over+c, 0)
	sum += c
	half := uint32((sum + bits.RotateLeft64(sum, 32)) >> 32)
	return bits.ReverseBytes16(uint16((half + bits.RotateLeft32(half, 16)) >> 16))
}

func portCheck(t *testing.T, rec *golden.Recorder, im golden.Impl[portFn], n int, b []byte, initial uint16) {
	t.Helper()
	want := refSum(b, initial)
	if got := goSum(b, initial); got != want {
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

// TestLong fills the accumulators with the largest words. 512 KiB is the limit
// up to which the AVX2 and SSE2 originals are exact.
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
				portSink += goSum(p, 0)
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
