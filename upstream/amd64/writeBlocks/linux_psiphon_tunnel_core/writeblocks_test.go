package xxhash

import (
	"bytes"
	"encoding/binary"
	"math/bits"
	"testing"
)

// xxh layout per asm: four uint64 accumulators v1..v4 at offsets 0..31.
type xxh struct{ v1, v2, v3, v4 uint64 }

var prime1v uint64 = 0x9E3779B185EBCA87
var prime2v uint64 = 0xC2B2AE3D27D4EB4F

// refAccumulate is the pure Go reference for the accumulator updates over all
// full 32-byte blocks; consumed = 32*(len/32).
func refAccumulate(x *xxh, b []byte) int {
	consumed := 32 * (len(b) / 32)
	for off := 0; off < consumed; off += 32 {
		for i := 0; i < 4; i++ {
			lane := binary.LittleEndian.Uint64(b[off+i*8:])
			p := &x.v1
			switch i {
			case 1:
				p = &x.v2
			case 2:
				p = &x.v3
			case 3:
				p = &x.v4
			}
			*p = bits.RotateLeft64(*p+lane*prime2v, 31) * prime1v
		}
	}
	return consumed
}

func TestWriteBlocks(t *testing.T) {
	// asm loop is do-while: precondition is len(b) >= 32
	for _, n := range []int{32, 64, 96, 128, 33, 65} {
		x := xxh{v1: 0x0102030405060708, v2: 0x1112131415161718, v3: 0x2122232425262728, v4: 0x3132333435363738}
		want := x
		b := make([]byte, n)
		for i := range b {
			b[i] = byte(i*131 + n)
		}
		ret := writeBlocks(&x, b)
		refConsumed := refAccumulate(&want, b)
		if x != want {
			t.Fatalf("len=%d: accumulators %+v want %+v", n, x, want)
		}
		if len(ret) != n-refConsumed {
			t.Fatalf("len=%d: tail len=%d want %d", n, len(ret), n-refConsumed)
		}
		if len(ret) > 0 && !bytes.Equal(ret, b[refConsumed:]) {
			t.Fatalf("len=%d: tail content mismatch", n)
		}
		if cap(ret) != len(ret) {
			t.Fatalf("len=%d: cap=%d want %d", n, cap(ret), len(ret))
		}
	}
	// full-block input leaves a zero-length tail
	x := xxh{v1: 1, v2: 2, v3: 3, v4: 4}
	ret := writeBlocks(&x, make([]byte, 32))
	if len(ret) != 0 || cap(ret) != 0 {
		t.Fatalf("len=%d cap=%d want 0/0", len(ret), cap(ret))
	}
	if x.v1 != bits.RotateLeft64(1, 31)*prime1v {
		t.Fatalf("zero-block accumulator wrong: %+v", x)
	}
}

func BenchmarkWriteBlocks(b *testing.B) {
	x := xxh{v1: 1, v2: 2, v3: 3, v4: 4}
	buf := make([]byte, 4096)
	for i := range buf {
		buf[i] = byte(i)
	}
	b.SetBytes(int64(len(buf)))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		writeBlocks(&x, buf)
	}
}
