//go:build !noasm && !appengine && !gccgo

// Test of the AVX-512 kernel updateAsm512 (CRC-64/NVMe) against a pure Go
// bitwise reference using the reversed NVMe polynomial
// 0x9a6c9329ac4bc9b5 (as in the upstream minio/crc64nvme package).
// Supported domain of the kernel: lengths that are multiples of 128 bytes
// (the upstream caller only feeds updateAsm512 p[:128*runs]); for len < 128
// the kernel returns crc unchanged. Lengths with a sub-128 tail are out of
// the kernel's contract and are not exercised.
package crc64nvme

import (
	"math/bits"
	"math/rand"
	"testing"
)

const nvmePoly = 0x9a6c9329ac4bc9b5

// refUpdate is the bitwise CRC-64/NVMe update (same external contract as
// minio/crc64nvme update: crc is kept complemented externally).
func refUpdate(crc uint64, p []byte) uint64 {
	c := ^crc
	for _, x := range p {
		c ^= uint64(x)
		for i := 0; i < 8; i++ {
			if c&1 == 1 {
				c = c>>1 ^ nvmePoly
			} else {
				c >>= 1
			}
		}
	}
	return ^c
}

func TestUpdateAsm512Differential(t *testing.T) {
	prng := rand.New(rand.NewSource(11))
	crc := uint64(prng.Uint64())
	for _, n := range []int{0, 128, 256, 384, 512, 1024} {
		p := make([]byte, n)
		for i := range p {
			p[i] = byte(prng.Intn(256))
		}
		want := refUpdate(crc, p)
		if got := updateAsm512(crc, p); got != want {
			t.Fatalf("len=%d: got %#x, want %#x", n, got, want)
		}
		if n > 0 && got0(want, crc) {
			t.Fatalf("len=%d: result equals input crc; kernel did not process", n)
		}
	}
}

func got0(a, b uint64) bool { return a == b }

// TestUpdateAsm512ShortInput: documented kernel behaviour for len < 128.
func TestUpdateAsm512ShortInput(t *testing.T) {
	for n := 0; n < 128; n += 7 {
		p := make([]byte, n)
		for i := range p {
			p[i] = byte(i * 5)
		}
		if got := updateAsm512(0x1234, p); got != 0x1234 {
			t.Fatalf("len=%d: got %#x, want unchanged 0x1234", n, got)
		}
	}
}

// TestUpdateAsm512FixedVector: CRC-64/NVMe vectors produced by the bitwise
// reference above.
func TestUpdateAsm512FixedVector(t *testing.T) {
	pattern := make([]byte, 128)
	for i := range pattern {
		pattern[i] = byte(i)
	}
	if got := updateAsm512(0, pattern); got != 0xa5296136625de4f7 {
		t.Errorf("128-byte pattern: got %#x, want 0xa5296136625de4f7", got)
	}
	zeros := make([]byte, 256)
	if got := updateAsm512(0, zeros); got != 0x8d7acedb3af0a44a {
		t.Errorf("256 zero bytes: got %#x, want 0x8d7acedb3af0a44a", got)
	}
}

// TestUpdateAsm512Chaining checks the streaming contract across 128-byte
// blocks: update(crc, ab) == update(update(crc, a), b).
func TestUpdateAsm512Chaining(t *testing.T) {
	prng := rand.New(rand.NewSource(12))
	p := make([]byte, 384)
	for i := range p {
		p[i] = byte(prng.Intn(256))
	}
	direct := updateAsm512(0, p)
	chained := updateAsm512(updateAsm512(0, p[:128]), p[128:])
	if direct != chained {
		t.Fatalf("chaining mismatch: direct %#x, chained %#x", direct, chained)
	}
	if ref := refUpdate(0, p); direct != ref {
		t.Fatalf("chained result %#x differs from reference %#x", direct, ref)
	}
}

func BenchmarkUpdateAsm512(b *testing.B) {
	p := make([]byte, 4096)
	prng := rand.New(rand.NewSource(2))
	for i := range p {
		p[i] = byte(prng.Intn(256))
	}
	crc := uint64(0)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		crc = updateAsm512(crc, p)
	}
	_ = bits.OnesCount64(crc)
}
