//go:build amd64

// Differential test of checksumAMD64 / checksumAVX2 / checksumSSE2 against a
// pure Go reference ported from the upstream sing-tun tschecksum
// checksumGeneric64 (little-endian path): the kernel sums big-endian 16-bit
// words over a 64-bit carry chain and returns the byte-swapped folded
// ones-complement sum without a final complement.
package tschecksum

import (
	"math/bits"
	"math/rand"
	"testing"
)

// refChecksum is the pure Go reference (LE machine, port of checksumGeneric64).
func refChecksum(b []byte, initial uint16) uint16 {
	// The kernel keeps the accumulator byte-swapped: it starts from the
	// byte-swapped initial, adds little-endian 16-bit words, folds, and
	// byte-swaps once at the end (no complement anywhere).
	ac, carry := uint64(bits.ReverseBytes16(initial)), uint64(0)
	i := 0
	for ; i+8 <= len(b); i += 8 {
		w := uint64(b[i]) | uint64(b[i+1])<<8 | uint64(b[i+2])<<16 | uint64(b[i+3])<<24 |
			uint64(b[i+4])<<32 | uint64(b[i+5])<<40 | uint64(b[i+6])<<48 | uint64(b[i+7])<<56
		var c uint64
		ac, c = bits.Add64(ac, w, carry)
		carry = c
	}
	rest := b[i:]
	if len(rest) >= 4 {
		w := uint64(rest[0]) | uint64(rest[1])<<8 | uint64(rest[2])<<16 | uint64(rest[3])<<24
		var c uint64
		ac, c = bits.Add64(ac, w, carry)
		carry = c
		rest = rest[4:]
	}
	if len(rest) >= 2 {
		w := uint64(rest[0]) | uint64(rest[1])<<8
		var c uint64
		ac, c = bits.Add64(ac, w, carry)
		carry = c
		rest = rest[2:]
	}
	if len(rest) >= 1 {
		var c uint64
		ac, c = bits.Add64(ac, uint64(rest[0]), carry)
		carry = c
	}
	sum, c := bits.Add32(uint32(ac>>32), uint32(ac&0xffffffff), uint32(carry))
	sum = (sum >> 16) + (sum & 0xffff) + c
	sum = (sum >> 16) + (sum & 0xffff)
	return bits.ReverseBytes16(uint16(sum))
}

var checksumImpls = []struct {
	name string
	fn   func([]byte, uint16) uint16
}{
	{"checksumAMD64", checksumAMD64},
	{"checksumAVX2", checksumAVX2},
	{"checksumSSE2", checksumSSE2},
}

var checksumSizes = []int{0, 1, 2, 3, 7, 8, 15, 16, 31, 32, 63, 64, 100, 127, 128, 129, 255, 256, 511, 1024, 2049}

func checksumInputs(n int, seed int64) []byte {
	prng := rand.New(rand.NewSource(seed))
	b := make([]byte, n)
	for i := range b {
		b[i] = byte(prng.Intn(256))
	}
	return b
}

func TestChecksumDifferential(t *testing.T) {
	for _, impl := range checksumImpls {
		for _, n := range checksumSizes {
			for _, initial := range []uint16{0, 0xffff, 0xa5c3} {
				b := checksumInputs(n, int64(n)*31+int64(initial))
				want := refChecksum(b, initial)
				if got := impl.fn(b, initial); got != want {
					t.Errorf("%s(len=%d,initial=0x%04x) = 0x%04x, want 0x%04x",
						impl.name, n, initial, got, want)
				}
			}
		}
	}
}

// TestChecksumFixedVectors checks hardcoded values derived from the pure Go
// reference above (big-endian 16-bit word sums, byte-swapped result).
func TestChecksumFixedVectors(t *testing.T) {
	cases := []struct {
		data    []byte
		initial uint16
		want    uint16
	}{
		{[]byte{0x01, 0x02}, 0, 0x0102},
		{[]byte{0x01, 0x02, 0x03}, 0, 0x0402},
		{[]byte{0x01, 0x02, 0x03}, 0x1234, 0x1636},
		{[]byte{0xff, 0xff, 0xff, 0xff}, 0xffff, 0xffff},
	}
	for _, impl := range checksumImpls {
		for i, c := range cases {
			if got := impl.fn(c.data, c.initial); got != c.want {
				t.Errorf("%s case %d: got 0x%04x, want 0x%04x", impl.name, i, got, c.want)
			}
			if ref := refChecksum(c.data, c.initial); ref != c.want {
				t.Errorf("reference case %d: got 0x%04x, want 0x%04x", i, ref, c.want)
			}
		}
	}
}

var checksumBenchData = func() []byte {
	prng := rand.New(rand.NewSource(1))
	b := make([]byte, 1024)
	for i := range b {
		b[i] = byte(prng.Intn(256))
	}
	return b
}()

func BenchmarkChecksumAMD64(b *testing.B) {
	for i := 0; i < b.N; i++ {
		checksumAMD64(checksumBenchData, 0)
	}
}

func BenchmarkChecksumAVX2(b *testing.B) {
	for i := 0; i < b.N; i++ {
		checksumAVX2(checksumBenchData, 0)
	}
}

func BenchmarkChecksumSSE2(b *testing.B) {
	for i := 0; i < b.N; i++ {
		checksumSSE2(checksumBenchData, 0)
	}
}
