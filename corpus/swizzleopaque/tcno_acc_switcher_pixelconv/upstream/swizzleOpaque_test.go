package pixelconv

import (
	"encoding/binary"
	"math/rand"
	"testing"
	"unsafe"
)

// Reference: upstream pixelconv.go SWAR kernels (the portable kernels the
// amd64 asm is generated against).
const laneMask64 = 0x000000FF000000FF
const greenMask64 = 0x0000FF000000FF00
const alphaKeep64 = 0xFF000000FF000000

func refKeepAlpha(dst, src []byte) {
	n := len(src)
	i := 0
	for ; i+8 <= n; i += 8 {
		v := binary.LittleEndian.Uint64(src[i : i+8])
		out := v&alphaKeep64 | (v>>16)&laneMask64 | v&greenMask64 | (v&laneMask64)<<16
		binary.LittleEndian.PutUint64(dst[i:i+8], out)
	}
	for ; i+4 <= n; i += 4 {
		v := binary.LittleEndian.Uint32(src[i : i+4])
		out := v&0xFF000000 | (v>>16)&0x000000FF | v&0x0000FF00 | (v&0x000000FF)<<16
		binary.LittleEndian.PutUint32(dst[i:i+4], out)
	}
}

func refOpaque(dst, src []byte) {
	n := len(src)
	i := 0
	for ; i+8 <= n; i += 8 {
		v := binary.LittleEndian.Uint64(src[i : i+8])
		out := uint64(0xFF000000FF000000) | (v>>16)&laneMask64 | v&greenMask64 | (v&laneMask64)<<16
		binary.LittleEndian.PutUint64(dst[i:i+8], out)
	}
	for ; i+4 <= n; i += 4 {
		v := binary.LittleEndian.Uint32(src[i : i+4])
		out := uint32(0xFF000000) | (v>>16)&0x000000FF | v&0x0000FF00 | (uint32(v)&0x000000FF)<<16
		binary.LittleEndian.PutUint32(dst[i:i+4], out)
	}
}

// alignedBytes returns a slice of n bytes whose first byte is aligned to
// align; the caller checks the real address before entering the kernel.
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

func randBytes(r *rand.Rand, n int) []byte {
	b := make([]byte, n)
	r.Read(b)
	return b
}

// kernelCases drives the three opaque kernels. The non-temporal kernel requires
// a 32-byte aligned destination (upstream alignedBuffer/vectorAlign); the other
// kernels accept unaligned destinations and are exercised both ways.
func TestSwizzleOpaqueKernels(t *testing.T) {
	rng := rand.New(rand.NewSource(2837203))
	kernels := []struct {
		name  string
		width int
		fn    func(dst, src []byte)
		align int
	}{
		{"AVX2", 32, swizzleOpaqueAVX2, 32},
		{"AVX2NT", 32, swizzleOpaqueAVX2NT, 32},
		{"SSSE3", 16, swizzleOpaqueSSSE3, 16},
	}
	sizes := []int{32, 64, 96, 128, 132, 256, 4096}
	for _, k := range kernels {
		for _, n := range sizes {
			src := randBytes(rng, n)
			want := make([]byte, n)
			refOpaque(want, src)
			covered := n &^ (k.width - 1)
			// Aligned destination path: check the real address.
			got := alignedBytes(n+16, k.align)
			if uintptr(unsafe.Pointer(&got[0]))%uintptr(k.align) != 0 {
				t.Fatalf("%s n=%d: dst not %d-byte aligned: %p", k.name, n, k.align, &got[0])
			}
			for i := range got {
				got[i] = 0xCC
			}
			k.fn(got, src)
			if string(got[:covered]) != string(want[:covered]) {
				t.Fatalf("%s n=%d aligned: prefix mismatch", k.name, n)
			}
			for i := covered; i < len(got); i++ {
				if got[i] != 0xCC {
					t.Fatalf("%s n=%d: tail byte %d overwritten: %#x", k.name, n, i, got[i])
				}
			}
			// Unaligned destination path for the kernels whose contract allows it.
			if k.name != "AVX2NT" {
				raw := make([]byte, n+32)
				off := 4
				if uintptr(unsafe.Pointer(&raw[off]))%16 == 0 {
					off = 8
				}
				u := raw[off : off+n : off+n]
				for i := range u {
					u[i] = 0xCC
				}
				k.fn(u, src)
				if string(u[:covered]) != string(want[:covered]) {
					t.Fatalf("%s n=%d unaligned: prefix mismatch", k.name, n)
				}
				for i := covered; i < n; i++ {
					if u[i] != 0xCC {
						t.Fatalf("%s n=%d: unaligned tail byte %d overwritten", k.name, n, i)
					}
				}
			}
		}
	}
}

func TestSwizzleOpaqueAVX2Repeat(t *testing.T) {
	rng := rand.New(rand.NewSource(2837204))
	n := 4096
	src := randBytes(rng, n)
	want := make([]byte, n)
	refOpaque(want, src)
	got := alignedBytes(n, 32)
	if uintptr(unsafe.Pointer(&got[0]))%32 != 0 {
		t.Fatalf("dst not 32-byte aligned: %p", &got[0])
	}
	for i := 0; i < 8; i++ {
		for j := range got {
			got[j] = 0
		}
		swizzleOpaqueAVX2NT(got, src)
		if string(got) != string(want) {
			t.Fatalf("iteration %d: AVX2NT mismatch", i)
		}
	}
}

func BenchmarkSwizzleOpaqueAVX2(b *testing.B) {
	src := alignedBytes(4096, 32)
	rand.Read(src)
	dst := alignedBytes(4096, 32)
	b.SetBytes(4096)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		swizzleOpaqueAVX2(dst, src)
	}
}

func BenchmarkSwizzleOpaqueAVX2NT(b *testing.B) {
	src := alignedBytes(4096, 32)
	rand.Read(src)
	dst := alignedBytes(4096, 32)
	if uintptr(unsafe.Pointer(&dst[0]))%32 != 0 {
		b.Fatalf("dst not 32-byte aligned: %p", &dst[0])
	}
	b.SetBytes(4096)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		swizzleOpaqueAVX2NT(dst, src)
	}
}

func BenchmarkSwizzleOpaqueSSSE3(b *testing.B) {
	src := alignedBytes(4096, 32)
	rand.Read(src)
	dst := alignedBytes(4096, 32)
	b.SetBytes(4096)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		swizzleOpaqueSSSE3(dst, src)
	}
}
