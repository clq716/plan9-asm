package zuc

import (
	"encoding/binary"
	"math/rand"
	"testing"
	"unsafe"
)

// useAVX selects the AVX path in the asm (0 = SSE/legacy path).
var useAVX bool

func alignedBytes(n, align int) []byte {
	raw := make([]byte, n+align)
	off := int(uintptr(unsafe.Pointer(&raw[0])) % uintptr(align))
	if off != 0 {
		off = align - off
	}
	b := raw[off : off+n : off+n]
	if n > 0 && uintptr(unsafe.Pointer(&b[0]))%uintptr(align) != 0 {
		panic("alignedBytes: not aligned")
	}
	return b
}

// roundTag4Ref is the tagSize=4 branch of upstream eia.go blockGeneric: t64
// starts as t<<32, four big-endian message words each XOR in 32 rounds of the
// sliding 64-bit keyword pair k[l]<<32|k[l+1], and the upper 32 bits become
// the new tag. Upstream block() also copies k[4:8] to k[0:4] after each block.
func roundTag4Ref(t *uint32, k *[8]uint32, p *[16]byte) {
	var t64 uint64 = uint64(*t) << 32
	for l := 0; l < 4; l++ {
		w := binary.BigEndian.Uint32(p[l*4 : l*4+4])
		k64 := uint64(k[l])<<32 | uint64(k[l+1])
		for j := 0; j < 32; j++ {
			t64 ^= ^(uint64(w>>31) - 1) & k64
			w <<= 1
			k64 <<= 1
		}
	}
	*t = uint32(t64 >> 32)
	copy(k[:4], k[4:])
}

func TestEiaRoundTag4(t *testing.T) {
	rng := rand.New(rand.NewSource(2837306))
	avxSaved := useAVX
	defer func() { useAVX = avxSaved }()
	for _, avx := range []bool{false, true} {
		useAVX = avx
		for i := 0; i < 64; i++ {
			var k [8]uint32
			for j := range k {
				k[j] = rng.Uint32()
			}
			// 16-byte aligned message buffer; check real address and BE roundtrip.
			pBuf := alignedBytes(16, 16)
			rng.Read(pBuf)
			if uintptr(unsafe.Pointer(&pBuf[0]))%16 != 0 {
				t.Fatalf("p not 16-aligned: %p", &pBuf[0])
			}
			var p [16]byte
			copy(p[:], pBuf)
			var rt [16]byte
			for w := 0; w < 4; w++ {
				binary.BigEndian.PutUint32(rt[w*4:], binary.BigEndian.Uint32(p[w*4:]))
			}
			if rt != p {
				t.Fatalf("BE roundtrip mismatch: %x != %x", rt, p)
			}

			t0 := rng.Uint32()
			// Snapshot the mutable keyword state for reference and target.
			kRef := k
			kAsm := k
			tRef := t0
			tBuf := alignedBytes(4, 16)
			if uintptr(unsafe.Pointer(&tBuf[0]))%16 != 0 {
				t.Fatalf("tag not 16-aligned: %p", &tBuf[0])
			}
			binary.LittleEndian.PutUint32(tBuf, t0)
			eiaRoundTag4((*uint32)(unsafe.Pointer(&tBuf[0])), &kAsm[0], &p[0])
			tAsm := binary.LittleEndian.Uint32(tBuf)
			roundTag4Ref(&tRef, &kRef, &p)
			if tAsm != tRef {
				t.Fatalf("avx=%v case %d: t = %#x want %#x", avx, i, tAsm, tRef)
			}
			for j := 0; j < 4; j++ {
				if kAsm[j] != kRef[j] || kAsm[j] != k[4+j] {
					t.Fatalf("avx=%v case %d: k[%d] = %#x want %#x (old k[%d]=%#x)", avx, i, j, kAsm[j], kRef[j], 4+j, k[4+j])
				}
			}
			for j := 4; j < 8; j++ {
				if kAsm[j] != k[j] {
					t.Fatalf("avx=%v case %d: k[%d] modified: %#x want %#x", avx, i, j, kAsm[j], k[j])
				}
			}
		}
	}
}

func BenchmarkEiaRoundTag4(b *testing.B) {
	useAVX = false
	var k [8]uint32
	rng := rand.New(rand.NewSource(1))
	for j := range k {
		k[j] = rng.Uint32()
	}
	var p [16]byte
	rng.Read(p[:])
	tBuf := alignedBytes(4, 16)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		eiaRoundTag4((*uint32)(unsafe.Pointer(&tBuf[0])), &k[0], &p[0])
	}
}
