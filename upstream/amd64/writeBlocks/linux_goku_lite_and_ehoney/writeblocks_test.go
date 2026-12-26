package xxhash

import (
	"encoding/binary"
	"math/bits"
	"testing"
)

// Digest layout per asm: four uint64 accumulators v1..v4 at offsets 0..31.
type Digest struct{ v1, v2, v3, v4 uint64 }

// XXH64 primes (asm loads these package variables).
var prime1v uint64 = 0x9E3779B185EBCA87
var prime2v uint64 = 0xC2B2AE3D27D4EB4F

// refWriteBlocks is the pure Go reference: standard XXH64 accumulate over all
// full 32-byte blocks, returning the number of bytes consumed (32*(len/32)).
func refWriteBlocks(d *Digest, b []byte) int {
	consumed := 32 * (len(b) / 32)
	for off := 0; off < consumed; off += 32 {
		for i := 0; i < 4; i++ {
			lane := binary.LittleEndian.Uint64(b[off+i*8:])
			p := &d.v1
			switch i {
			case 1:
				p = &d.v2
			case 2:
				p = &d.v3
			case 3:
				p = &d.v4
			}
			*p = bits.RotateLeft64(*p+lane*prime2v, 31) * prime1v
		}
	}
	return consumed
}

func TestWriteBlocks(t *testing.T) {
	// asm loop is do-while: precondition is len(b) >= 32
	for _, n := range []int{32, 64, 96, 128, 33, 65} {
		d := Digest{v1: 0x0102030405060708, v2: 0x1112131415161718, v3: 0x2122232425262728, v4: 0x3132333435363738}
		want := d
		b := make([]byte, n)
		for i := range b {
			b[i] = byte(i*131 + n)
		}
		got := writeBlocks(&d, b)
		refConsumed := refWriteBlocks(&want, b)
		if got != refConsumed {
			t.Fatalf("len=%d: consumed=%d want %d", n, got, refConsumed)
		}
		if d != want {
			t.Fatalf("len=%d: accumulators %+v want %+v", n, d, want)
		}
		if got%32 != 0 || got > n {
			t.Fatalf("len=%d: consumed %d not a multiple of 32 within n", n, got)
		}
	}
	// explicit zero-block vector: 32 zero bytes from seeds 1,2,3,4
	d := Digest{v1: 1, v2: 2, v3: 3, v4: 4}
	n := writeBlocks(&d, make([]byte, 32))
	if n != 32 {
		t.Fatalf("consumed=%d want 32", n)
	}
	if d.v1 != bits.RotateLeft64(1, 31)*prime1v || d.v2 != bits.RotateLeft64(2, 31)*prime1v ||
		d.v3 != bits.RotateLeft64(3, 31)*prime1v || d.v4 != bits.RotateLeft64(4, 31)*prime1v {
		t.Fatalf("zero-block accumulators wrong: %+v", d)
	}
}

func BenchmarkWriteBlocks(b *testing.B) {
	d := Digest{v1: 1, v2: 2, v3: 3, v4: 4}
	buf := make([]byte, 4096)
	for i := range buf {
		buf[i] = byte(i)
	}
	b.SetBytes(int64(len(buf)))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		writeBlocks(&d, buf)
	}
}
