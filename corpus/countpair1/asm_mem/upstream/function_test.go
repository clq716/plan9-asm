//go:build amd64 && !purego

// countPair1_amd64.s dispatches on github.com/segmentio/asm/cpu.X86, a uint64
// bitset in which upstream x86.ABI() puts AVX at bit 7 and AVX2 at bit 8; the
// assembly selects its AVX2 path with "BTL $0x08, X86+0(SB)". The module path
// of this directory is that package path, so the reference in the unmodified
// assembly resolves to X86 below and both paths can be exercised.
package mem

import (
	"bytes"
	"fmt"
	"math/rand"
	"testing"
)

const x86AVX2 = 1 << 8

// X86 stands in for github.com/segmentio/asm/cpu.X86 (upstream type x86.CPU).
var X86 uint64

// countPair1Ref is upstream mem.countPairGeneric for n == 1: the number of
// adjacent equal bytes.
func countPair1Ref(b []byte) int {
	c := 0
	for i := 1; i < len(b); i++ {
		if b[i-1] == b[i] {
			c++
		}
	}
	return c
}

func groups(values ...[]byte) []byte {
	return bytes.Join(values, nil)
}

func repeat(v []byte, n int) []byte {
	out := make([]byte, 0, len(v)*n)
	for i := 0; i < n; i++ {
		out = append(out, v...)
	}
	return out
}

// Vectors and expected counts from upstream mem/count_pair_test.go (N=1).
var countPair1Vectors = []struct {
	name  string
	input []byte
	count int
}{
	{"empty input", nil, 0},
	{"input with only one item", []byte{1}, 0},
	{"input with two non-equal items", []byte{1, 2}, 0},
	{"input with two equal items", []byte{1, 1}, 1},
	{"input with two equal items in the middle", []byte{0, 1, 2, 3, 4, 5, 5, 6, 7, 8, 9}, 1},
	{"input with two equal items at the end", []byte{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 9}, 1},
	{
		"input with many equal items at the beginning of a long sequence",
		groups(repeat([]byte{0}, 9), repeat([]byte{0, 1, 2, 3, 4, 5, 6, 7, 8}, 16)),
		9,
	},
	{
		"input with many equal items in the middle of a long sequence",
		groups(repeat([]byte{0, 1, 2, 3, 4, 5, 6, 7, 8}, 8), repeat([]byte{0}, 9), repeat([]byte{0, 1, 2, 3, 4, 5, 6, 7, 8}, 8)),
		9,
	},
	{
		"input with many equal items in a long sequence",
		repeat([]byte{0, 1, 2, 3, 4, 5, 6, 7, 0}, 16),
		15,
	},
}

// Sizes around the AVX2 loop thresholds: 256/128/64/32/16 bytes plus one.
var countPair1Sizes = []int{0, 1, 2, 16, 17, 18, 32, 33, 34, 64, 65, 66, 128, 129, 130, 257, 258, 259, 300, 1024, 4096}

func countPair1Inputs(n int) (low, high []byte) {
	prng := rand.New(rand.NewSource(int64(n)))
	low, high = make([]byte, n), make([]byte, n)
	for i := range low {
		low[i] = byte(prng.Intn(4))
		high[i] = byte(prng.Intn(256))
	}
	return low, high
}

func TestCountPair1(t *testing.T) {
	for _, path := range []struct {
		name string
		x86  uint64
	}{{"avx2", x86AVX2}, {"generic", 0}} {
		t.Run(path.name, func(t *testing.T) {
			for _, v := range countPair1Vectors {
				X86 = path.x86
				got := countPair1(v.input)
				X86 = 0
				if got != v.count {
					t.Errorf("%s: countPair1 = %d, want %d", v.name, got, v.count)
				}
				if want := countPair1Ref(v.input); want != v.count {
					t.Errorf("%s: reference = %d, want %d", v.name, want, v.count)
				}
			}
			for _, n := range countPair1Sizes {
				low, high := countPair1Inputs(n)
				for name, in := range map[string][]byte{"low entropy": low, "high entropy": high} {
					X86 = path.x86
					got := countPair1(in)
					X86 = 0
					if want := countPair1Ref(in); got != want {
						t.Errorf("n=%d %s: countPair1 = %d, want %d", n, name, got, want)
					}
				}
			}
		})
	}
}

func BenchmarkCountPair1(b *testing.B) {
	X86 = x86AVX2
	defer func() { X86 = 0 }()
	for _, n := range []int{1024, 16 * 1024} {
		b.Run(fmt.Sprintf("N=%d", n), func(b *testing.B) {
			input := make([]byte, n)
			for i := range input {
				input[i] = byte(i)
			}
			b.SetBytes(int64(n))
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				if c := countPair1(input); c != 0 {
					b.Fatal("unexpected result:", c)
				}
			}
		})
	}
}
