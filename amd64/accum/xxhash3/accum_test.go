//go:build amd64

// Test of accumAVX2 / accumSSE2 (xxhash3): the kernels consume the upstream
// 192-byte XXH3 secret table and are called from Hash with lengths > 240.
// Reference: upstream accum_scalar.go zstd-style accumulator, ported verbatim.
package xxhash3

import (
	"encoding/binary"
	"math/rand"
	"testing"
	"unsafe"
)

const (
	_stripe = 64
	_block  = 1024

	prime32_1 = 2654435761
)

// upstreamSecret is the 192-byte xsecret table from bytedance/gopkg
// util/xxhash3/consts.go.
var upstreamSecret = [192]byte{
	0xb8, 0xfe, 0x6c, 0x39, 0x23, 0xa4, 0x4b, 0xbe, 0x7c, 0x01, 0x81, 0x2c, 0xf7, 0x21, 0xad, 0x1c,
	0xde, 0xd4, 0x6d, 0xe9, 0x83, 0x90, 0x97, 0xdb, 0x72, 0x40, 0xa4, 0xa4, 0xb7, 0xb3, 0x67, 0x1f,
	0xcb, 0x79, 0xe6, 0x4e, 0xcc, 0xc0, 0xe5, 0x78, 0x82, 0x5a, 0xd0, 0x7d, 0xcc, 0xff, 0x72, 0x21,
	0xb8, 0x08, 0x46, 0x74, 0xf7, 0x43, 0x24, 0x8e, 0xe0, 0x35, 0x90, 0xe6, 0x81, 0x3a, 0x26, 0x4c,
	0x3c, 0x28, 0x52, 0xbb, 0x91, 0xc3, 0x00, 0xcb, 0x88, 0xd0, 0x65, 0x8b, 0x1b, 0x53, 0x2e, 0xa3,
	0x71, 0x64, 0x48, 0x97, 0xa2, 0x0d, 0xf9, 0x4e, 0x38, 0x19, 0xef, 0x46, 0xa9, 0xde, 0xac, 0xd8,
	0xa8, 0xfa, 0x76, 0x3f, 0xe3, 0x9c, 0x34, 0x3f, 0xf9, 0xdc, 0xbb, 0xc7, 0xc7, 0x0b, 0x4f, 0x1d,
	0x8a, 0x51, 0xe0, 0x4b, 0xcd, 0xb4, 0x59, 0x31, 0xc8, 0x9f, 0x7e, 0xc9, 0xd9, 0x78, 0x73, 0x64,
	0xea, 0xc5, 0xac, 0x83, 0x34, 0xd3, 0xeb, 0xc3, 0xc5, 0x81, 0xa0, 0xff, 0xfa, 0x13, 0x63, 0xeb,
	0x17, 0x0d, 0xdd, 0x51, 0xb7, 0xf0, 0xda, 0x49, 0xd3, 0x16, 0x55, 0x26, 0x29, 0xd4, 0x68, 0x9e,
	0x2b, 0x16, 0xbe, 0x58, 0x7d, 0x47, 0xa1, 0xfc, 0x8f, 0xf8, 0xb8, 0xd1, 0x7a, 0xd0, 0x31, 0xce,
	0x45, 0xcb, 0x3a, 0x8f, 0x95, 0x16, 0x04, 0x28, 0xaf, 0xd7, 0xfb, 0xca, 0xbb, 0x4b, 0x40, 0x7e,
}

func le64(b []byte) uint64 { return binary.LittleEndian.Uint64(b) }

// accumScalarRef is upstream accum_scalar.go accumScalar with the secret
// passed as a byte slice and no external runtimex dependency.
func accumScalarRef(xacc *[8]uint64, xinput []byte, xsecret []byte, l uintptr) {
	if l == 0 {
		return
	}
	off := uintptr(0)
	j := uintptr(0)
	for ; j < (l-1)/_block; j++ {
		k := uintptr(0)
		for i := 0; i < 16; i++ {
			dataVec0 := le64(xinput[off+8*0:])
			keyVec := dataVec0 ^ le64(xsecret[k+8*0:])
			xacc[1] += dataVec0
			xacc[0] += (keyVec & 0xffffffff) * (keyVec >> 32)

			dataVec1 := le64(xinput[off+8*1:])
			keyVec1 := dataVec1 ^ le64(xsecret[k+8*1:])
			xacc[0] += dataVec1
			xacc[1] += (keyVec1 & 0xffffffff) * (keyVec1 >> 32)

			dataVec2 := le64(xinput[off+8*2:])
			keyVec2 := dataVec2 ^ le64(xsecret[k+8*2:])
			xacc[3] += dataVec2
			xacc[2] += (keyVec2 & 0xffffffff) * (keyVec2 >> 32)

			dataVec3 := le64(xinput[off+8*3:])
			keyVec3 := dataVec3 ^ le64(xsecret[k+8*3:])
			xacc[2] += dataVec3
			xacc[3] += (keyVec3 & 0xffffffff) * (keyVec3 >> 32)

			dataVec4 := le64(xinput[off+8*4:])
			keyVec4 := dataVec4 ^ le64(xsecret[k+8*4:])
			xacc[5] += dataVec4
			xacc[4] += (keyVec4 & 0xffffffff) * (keyVec4 >> 32)

			dataVec5 := le64(xinput[off+8*5:])
			keyVec5 := dataVec5 ^ le64(xsecret[k+8*5:])
			xacc[4] += dataVec5
			xacc[5] += (keyVec5 & 0xffffffff) * (keyVec5 >> 32)

			dataVec6 := le64(xinput[off+8*6:])
			keyVec6 := dataVec6 ^ le64(xsecret[k+8*6:])
			xacc[7] += dataVec6
			xacc[6] += (keyVec6 & 0xffffffff) * (keyVec6 >> 32)

			dataVec7 := le64(xinput[off+8*7:])
			keyVec7 := dataVec7 ^ le64(xsecret[k+8*7:])
			xacc[6] += dataVec7
			xacc[7] += (keyVec7 & 0xffffffff) * (keyVec7 >> 32)

			off += _stripe
			k += 8
		}
		for w := 0; w < 8; w++ {
			xacc[w] ^= xacc[w] >> 47
			xacc[w] ^= le64(xsecret[128+8*w:])
			xacc[w] *= prime32_1
		}
	}
	l -= _block * j

	if l > 0 {
		k := uintptr(0)
		i := uintptr(0)
		for ; i < (l-1)/_stripe; i++ {
			dataVec := le64(xinput[off+8*0:])
			keyVec := dataVec ^ le64(xsecret[k+8*0:])
			xacc[1] += dataVec
			xacc[0] += (keyVec & 0xffffffff) * (keyVec >> 32)

			dataVec1 := le64(xinput[off+8*1:])
			keyVec1 := dataVec1 ^ le64(xsecret[k+8*1:])
			xacc[0] += dataVec1
			xacc[1] += (keyVec1 & 0xffffffff) * (keyVec1 >> 32)

			dataVec2 := le64(xinput[off+8*2:])
			keyVec2 := dataVec2 ^ le64(xsecret[k+8*2:])
			xacc[3] += dataVec2
			xacc[2] += (keyVec2 & 0xffffffff) * (keyVec2 >> 32)

			dataVec3 := le64(xinput[off+8*3:])
			keyVec3 := dataVec3 ^ le64(xsecret[k+8*3:])
			xacc[2] += dataVec3
			xacc[3] += (keyVec3 & 0xffffffff) * (keyVec3 >> 32)

			dataVec4 := le64(xinput[off+8*4:])
			keyVec4 := dataVec4 ^ le64(xsecret[k+8*4:])
			xacc[5] += dataVec4
			xacc[4] += (keyVec4 & 0xffffffff) * (keyVec4 >> 32)

			dataVec5 := le64(xinput[off+8*5:])
			keyVec5 := dataVec5 ^ le64(xsecret[k+8*5:])
			xacc[4] += dataVec5
			xacc[5] += (keyVec5 & 0xffffffff) * (keyVec5 >> 32)

			dataVec6 := le64(xinput[off+8*6:])
			keyVec6 := dataVec6 ^ le64(xsecret[k+8*6:])
			xacc[7] += dataVec6
			xacc[6] += (keyVec6 & 0xffffffff) * (keyVec6 >> 32)

			dataVec7 := le64(xinput[off+8*7:])
			keyVec7 := dataVec7 ^ le64(xsecret[k+8*7:])
			xacc[6] += dataVec7
			xacc[7] += (keyVec7 & 0xffffffff) * (keyVec7 >> 32)

			off += _stripe
			k += 8
		}
		l -= _stripe * i
		if l > 0 {
			off -= _stripe - l
			k = 121
			dataVec := le64(xinput[off+8*0:])
			keyVec := dataVec ^ le64(xsecret[k+8*0:])
			xacc[1] += dataVec
			xacc[0] += (keyVec & 0xffffffff) * (keyVec >> 32)

			dataVec1 := le64(xinput[off+8*1:])
			keyVec1 := dataVec1 ^ le64(xsecret[k+8*1:])
			xacc[0] += dataVec1
			xacc[1] += (keyVec1 & 0xffffffff) * (keyVec1 >> 32)

			dataVec2 := le64(xinput[off+8*2:])
			keyVec2 := dataVec2 ^ le64(xsecret[k+8*2:])
			xacc[3] += dataVec2
			xacc[2] += (keyVec2 & 0xffffffff) * (keyVec2 >> 32)

			dataVec3 := le64(xinput[off+8*3:])
			keyVec3 := dataVec3 ^ le64(xsecret[k+8*3:])
			xacc[2] += dataVec3
			xacc[3] += (keyVec3 & 0xffffffff) * (keyVec3 >> 32)

			dataVec4 := le64(xinput[off+8*4:])
			keyVec4 := dataVec4 ^ le64(xsecret[k+8*4:])
			xacc[5] += dataVec4
			xacc[4] += (keyVec4 & 0xffffffff) * (keyVec4 >> 32)

			dataVec5 := le64(xinput[off+8*5:])
			keyVec5 := dataVec5 ^ le64(xsecret[k+8*5:])
			xacc[4] += dataVec5
			xacc[5] += (keyVec5 & 0xffffffff) * (keyVec5 >> 32)

			dataVec6 := le64(xinput[off+8*6:])
			keyVec6 := dataVec6 ^ le64(xsecret[k+8*6:])
			xacc[7] += dataVec6
			xacc[6] += (keyVec6 & 0xffffffff) * (keyVec6 >> 32)

			dataVec7 := le64(xinput[off+8*7:])
			keyVec7 := dataVec7 ^ le64(xsecret[k+8*7:])
			xacc[6] += dataVec7
			xacc[7] += (keyVec7 & 0xffffffff) * (keyVec7 >> 32)
		}
	}
}

func TestAccumCrossKernel(t *testing.T) {
	// Verify the embedded secret matches upstream consts.go words at 128..191.
	for w := 0; w < 8; w++ {
		want := []uint64{0xc3ebd33483acc5ea, 0xeb6313faffa081c5, 0x49daf0b751dd0d17,
			0x9e68d429265516d3, 0xfca1477d58be162b, 0xce31d07ad1b8f88f,
			0x280416958f3acb45, 0x7e404bbbcafbd7af}[w]
		if got := le64(upstreamSecret[128+8*w:]); got != want {
			t.Fatalf("secret[%d] = %#x want %#x", 128+8*w, got, want)
		}
	}
	prng := rand.New(rand.NewSource(75))
	// Input lengths that actually reach accum from upstream Hash (>240).
	for _, length := range []uintptr{241, 256, 512, 1000, 1023, 1024, 1025, 2048, 4096} {
		data := make([]byte, length)
		prng.Read(data)
		var seed [8]uint64
		for i := range seed {
			seed[i] = prng.Uint64()
		}
		refAcc := seed
		sseAcc := seed
		avxAcc := seed
		accumScalarRef(&refAcc, data, upstreamSecret[:], length)
		accumSSE2(&sseAcc, unsafe.Pointer(&data[0]), unsafe.Pointer(&upstreamSecret[0]), length)
		accumAVX2(&avxAcc, unsafe.Pointer(&data[0]), unsafe.Pointer(&upstreamSecret[0]), length)
		for i := range refAcc {
			if sseAcc[i] != refAcc[i] {
				t.Fatalf("len=%d acc[%d]: SSE2=%d scalar=%d", length, i, sseAcc[i], refAcc[i])
			}
			if avxAcc[i] != refAcc[i] {
				t.Fatalf("len=%d acc[%d]: AVX2=%d scalar=%d", length, i, avxAcc[i], refAcc[i])
			}
			if sseAcc[i] != avxAcc[i] {
				t.Fatalf("len=%d acc[%d]: SSE2=%d AVX2=%d", length, i, sseAcc[i], avxAcc[i])
			}
		}
	}
}

func benchAccum(b *testing.B, f func(*[8]uint64, unsafe.Pointer, unsafe.Pointer, uintptr)) {
	const n = 4096
	data := make([]byte, n)
	rand.New(rand.NewSource(1)).Read(data)
	var acc [8]uint64
	b.SetBytes(n)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		f(&acc, unsafe.Pointer(&data[0]), unsafe.Pointer(&upstreamSecret[0]), n)
	}
}

func BenchmarkAccumAVX2(b *testing.B) { benchAccum(b, accumAVX2) }
func BenchmarkAccumSSE2(b *testing.B) { benchAccum(b, accumSSE2) }
