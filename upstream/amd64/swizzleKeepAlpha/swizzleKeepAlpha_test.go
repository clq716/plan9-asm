package pixelconv

import (
	"encoding/binary"
	"math/rand"
	"testing"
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

func randBytes(r *rand.Rand, n int) []byte {
	b := make([]byte, n)
	r.Read(b)
	return b
}

func TestSwizzleKeepAlphaAVX2(t *testing.T) {
	rng := rand.New(rand.NewSource(2837201))
	for i := 0; i < 64; i++ {
		n := 32 * (1 + rng.Intn(8))
		src := randBytes(rng, n)
		want := make([]byte, n)
		refKeepAlpha(want, src)
		got := make([]byte, n)
		swizzleKeepAlphaAVX2(got, src)
		if string(got) != string(want) {
			t.Fatalf("case %d n=%d: got %x want %x", i, n, got, want)
		}
	}
}

func TestSwizzleKeepAlphaSSSE3(t *testing.T) {
	rng := rand.New(rand.NewSource(2837202))
	for i := 0; i < 64; i++ {
		n := 32 * (1 + rng.Intn(8))
		src := randBytes(rng, n)
		want := make([]byte, n)
		refKeepAlpha(want, src)
		got := make([]byte, n)
		swizzleKeepAlphaSSSE3(got, src)
		if string(got) != string(want) {
			t.Fatalf("case %d n=%d: got %x want %x", i, n, got, want)
		}
	}
}




func BenchmarkSwizzleKeepAlphaAVX2(b *testing.B) {
	src := randBytes(rand.New(rand.NewSource(1)), 4096)
	dst := make([]byte, 4096)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		swizzleKeepAlphaAVX2(dst, src)
	}
}

func BenchmarkSwizzleKeepAlphaSSSE3(b *testing.B) {
	src := randBytes(rand.New(rand.NewSource(1)), 4096)
	dst := make([]byte, 4096)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		swizzleKeepAlphaSSSE3(dst, src)
	}
}



