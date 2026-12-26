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

// roundTag8Ref mirrors upstream eia256.go block256Generic tagSize=8
// (tagWords=2): two tag words, 8 keyword words, 4 big-endian message words per
// block, and the keyword ring copy k[0:4] = k[4:8] at the end.
func roundTag8Ref(t *[2]uint32, k *[8]uint32, p *[16]byte) {
	for l := 0; l < 4; l++ {
		w := binary.BigEndian.Uint32(p[l*4 : l*4+4])
		k1 := k[2+l]
		for i := 0; i < 32; i++ {
			wBit := ^(w>>31 - 1)
			for j := 0; j < 2; j++ {
				t[j] ^= wBit & k[j]
			}
			w <<= 1
			k[0] = (k[0] << 1) | (k[1] >> 31)
			k[1] = (k[1] << 1) | (k1 >> 31)
			k1 <<= 1
		}
	}
	copy(k[:4], k[4:])
}

func TestEia256RoundTag8(t *testing.T) {
	rng := rand.New(rand.NewSource(2837307))
	avxSaved := useAVX
	defer func() { useAVX = avxSaved }()
	for _, avx := range []bool{false, true} {
		useAVX = avx
		for i := 0; i < 64; i++ {
			var k [8]uint32
			for j := range k {
				k[j] = rng.Uint32()
			}
			// 8-byte tag storage aligned to 16 bytes; check the real address.
			tBuf := alignedBytes(8, 16)
			if uintptr(unsafe.Pointer(&tBuf[0]))%16 != 0 {
				t.Fatalf("tag not 16-aligned: %p", &tBuf[0])
			}
			pBuf := alignedBytes(16, 16)
			rng.Read(pBuf)
			var p [16]byte
			copy(p[:], pBuf)
			var rt [16]byte
			for w := 0; w < 4; w++ {
				binary.BigEndian.PutUint32(rt[w*4:], binary.BigEndian.Uint32(p[w*4:]))
			}
			if rt != p {
				t.Fatalf("BE roundtrip mismatch: %x != %x", rt, p)
			}
			t0 := [2]uint32{rng.Uint32(), rng.Uint32()}
			// Snapshot the mutable tag and keyword state before the call.
			kRef := k
			kAsm := k
			tRef := t0
			copy(tBuf, unsafe.Slice((*byte)(unsafe.Pointer(&t0[0])), 8))
			eia256RoundTag8((*uint32)(unsafe.Pointer(&tBuf[0])), &kAsm[0], &p[0])
			var tAsm [2]uint32
			copy(unsafe.Slice((*byte)(unsafe.Pointer(&tAsm[0])), 8), tBuf)
			roundTag8Ref(&tRef, &kRef, &p)
			for j := 0; j < 2; j++ {
				if tAsm[j] != tRef[j] {
					t.Fatalf("avx=%v case %d: t[%d] = %#x want %#x", avx, i, j, tAsm[j], tRef[j])
				}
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

func BenchmarkEia256RoundTag8(b *testing.B) {
	useAVX = false
	var k [8]uint32
	var p [16]byte
	rng := rand.New(rand.NewSource(1))
	for j := range k {
		k[j] = rng.Uint32()
	}
	rng.Read(p[:])
	tBuf := alignedBytes(8, 16)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		eia256RoundTag8((*uint32)(unsafe.Pointer(&tBuf[0])), &k[0], &p[0])
	}
}
