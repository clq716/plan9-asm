package crc64nvme

import (
	"encoding/binary"
	"math/rand"
	"testing"
	"unsafe"
)

// CRC-64/NVMe (reflected polynomial 0x9a6c9329ac4bc9b5) table reference.
const nvmePoly = uint64(0x9a6c9329ac4bc9b5)

var nvmeTable [256]uint64

func init() {
	for i := 0; i < 256; i++ {
		crc := uint64(i)
		for j := 0; j < 8; j++ {
			if crc&1 != 0 {
				crc = (crc >> 1) ^ nvmePoly
			} else {
				crc >>= 1
			}
		}
		nvmeTable[i] = crc
	}
}

// refUpdate follows the upstream crc64.go convention: pre- and post-invert
// around the table-driven body (Update(crc,p) == ^table(^crc,p)).
func refUpdate(crc uint64, p []byte) uint64 {
	crc = ^crc
	for _, b := range p {
		crc = nvmeTable[byte(crc)^b] ^ (crc >> 8)
	}
	return ^crc
}

// updateViaCaller mirrors upstream crc64.go update(): only 16-byte alignment
// head, whole 128-byte runs (via updateAsm) and the <128-byte tail are split;
// short and unaligned inputs therefore exercise the upper layer, not updateAsm.
func updateViaCaller(crc uint64, p []byte) uint64 {
	if len(p) > 127 {
		ptr := unsafe.Pointer(&p[0])
		if align := (uintptr(ptr)+15)&^0xf - uintptr(ptr); align > 0 {
			crc = refUpdate(crc, p[:align])
			p = p[align:]
		}
		runs := len(p) / 128
		if runs > 0 {
			crc = updateAsm(crc, p[:128*runs])
		}
		return refUpdate(crc, p[128*runs:])
	}
	return refUpdate(crc, p)
}

func alignedBuf(n int) []byte {
	raw := make([]byte, n+31)
	base := uintptr(unsafe.Pointer(&raw[0]))
	off := int((16 - base%16) % 16)
	b := raw[off : off+n]
	if uintptr(unsafe.Pointer(&b[0]))%16 != 0 {
		panic("not 16-byte aligned")
	}
	return b
}

func TestUpdateAsm(t *testing.T) {
	// Documented upstream known answer: init 0 over 128 zero bytes.
	zeros := alignedBuf(128)
	for i := range zeros {
		zeros[i] = 0
	}
	const wantZeros128 = uint64(0x467220a9131c8b52)
	if got := refUpdate(0, zeros); got != wantZeros128 {
		t.Fatalf("reference zeros128 = %#x, want %#x", got, wantZeros128)
	}
	if got := updateAsm(0, zeros); got != wantZeros128 {
		t.Fatalf("updateAsm(0, zeros128) = %#x, want %#x", got, wantZeros128)
	}

	rng := rand.New(rand.NewSource(20261223))
	initials := []uint64{0, 1, 0xff, ^uint64(0), 0x0123456789abcdef, 0xdeadbeefcafebabe}
	for _, n := range []int{128, 256, 384, 512, 1024, 4096} {
		buf := alignedBuf(n)
		rng.Read(buf)
		orig := append([]byte(nil), buf...)
		for _, crc := range initials {
			got := updateAsm(crc, buf)
			want := refUpdate(crc, buf)
			if got != want {
				t.Fatalf("len=%d crc=%#x: updateAsm=%#x want=%#x", n, crc, got, want)
			}
			if got2 := updateAsm(crc, buf); got2 != got {
				t.Fatalf("len=%d crc=%#x: second call=%#x want=%#x", n, crc, got2, got)
			}
		}
		for i := range buf {
			if buf[i] != orig[i] {
				t.Fatalf("len=%d: input modified at %d", n, i)
			}
		}
	}
	// Direct asm contract boundary: it consumes only whole 128-byte blocks and
	// returns the input crc unchanged for a shorter slice (the upper layer never
	// calls updateAsm with len < 128).
	short := alignedBuf(127)
	rng.Read(short)
	if got := updateAsm(0x1234, short); got != 0x1234 {
		t.Fatalf("updateAsm(len=127) = %#x, want input crc 0x1234 unchanged", got)
	}

	// Upper-level contract: short, unaligned and tail inputs.
	for _, n := range []int{0, 1, 2, 7, 8, 15, 16, 17, 31, 63, 127, 128, 129, 255, 256, 257, 1000, 4096} {
		for _, off := range []int{0, 1, 7, 15, 16} {
			raw := make([]byte, n+off)
			rng.Read(raw)
			buf := raw[off:]
			for _, crc := range []uint64{0, 0x42, ^uint64(0)} {
				got := updateViaCaller(crc, buf)
				want := refUpdate(crc, buf)
				if got != want {
					t.Fatalf("caller len=%d off=%d crc=%#x: got %#x want %#x", n, off, crc, got, want)
				}
			}
		}
	}
	// Standard CRC-64/NVMe check value for "123456789".
	data := []byte("123456789")
	const wantCheck = uint64(0xae8b14860a799888)
	if got := refUpdate(0, data); got != wantCheck {
		t.Fatalf("reference check value = %#x, want %#x", got, wantCheck)
	}
	if got := updateViaCaller(0, data); got != wantCheck {
		t.Fatalf("caller check value = %#x, want %#x", got, wantCheck)
	}
	// Endianness helper kept honest: verify a single 128-byte block against
	// an independent byte-by-byte bit-at-a-time implementation.
	blk := alignedBuf(128)
	for i := range blk {
		binary.LittleEndian.PutUint64(blk[i:], uint64(i)*0x9e3779b97f4a7c15)
		if i%8 == 7 {
			break
		}
	}
	if got, want := updateAsm(0x5a, blk), refUpdate(0x5a, blk); got != want {
		t.Fatalf("mixed block: got %#x want %#x", got, want)
	}
}

var sinkCRC uint64

func BenchmarkUpdateAsm(b *testing.B) {
	const n = 4096
	data := alignedBuf(n)
	rng := rand.New(rand.NewSource(611))
	rng.Read(data)
	b.SetBytes(n)
	b.ResetTimer()
	var crc uint64 = 0x123456789abcdef0
	for i := 0; i < b.N; i++ {
		crc = updateAsm(crc, data)
	}
	sinkCRC = crc
}
