package sm4

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math/bits"
	"testing"

	upstream "plan9asm/crypto/corpus/encryptsm4xts/gmsm_sm4/arm64/upstream"
	"plan9asm/crypto/internal/check"
)

type optFn = func(xk *uint32, tweak *[BlockSize]byte, dst, src []byte, isGB bool)

var impls = []check.Impl[optFn]{
	{Name: "official", Need: "aes pmull", Fn: check.Cast[optFn](upstream.OfficialEncryptSm4Xts)},
	{Name: "opt", Need: "aes pmull sm4", Enable: func() { useSM4E = true }, Fn: encryptSm4Xts},
	{Name: "opt-nosm4", Need: "aes pmull", Enable: func() { useSM4E = false }, Fn: encryptSm4Xts},
}

func TestOpt(t *testing.T) {
	rec := check.Open(t)
	check.Each(t, impls, func(im check.Impl[optFn]) {
		rng := check.NewRand(1) // the same inputs for every implementation
		var lens []int
		for n := 16; n < 16*19; n++ {
			lens = append(lens, n)
		}
		lens = append(lens, 16*19, 511, 1024, 4096+13)
		for _, n := range lens {
			for k := 0; k < 2; k++ {
				gb := k == 1
				xk := make([]uint32, 32)
				check.Fill(rng, xk)
				tw := check.New[[BlockSize]byte](k)
				check.Fill(rng, tw[:])
				src := check.Place[byte](k, n)
				check.Fill(rng, src)
				if n%5 == 0 {
					check.FillEdge(rng, src)
				}
				dst := check.Place[byte](k+1, n)
				if n%3 == 0 { // in place
					dst = src
				}
				want, wantTw := refXts(xk, *tw, src, gb, false)
				c := rec.Case(im.Name, fmt.Sprint("gb", gb, " blocks", min(n/16, 9), " tail", n%16), xk, tw[:], src, gb)
				im.Fn(&xk[0], tw, dst, src, gb)
				if !bytes.Equal(dst, want) || *tw != wantTw {
					t.Fatalf("%s: n=%d gb=%v: wrong output", im.Name, n, gb)
				}
				c.Out(dst, tw[:])
			}
		}
	})
}

func BenchmarkOpt(b *testing.B) {
	xk := make([]uint32, 32)
	check.Fill(check.NewRand(2), xk)
	var tw [BlockSize]byte
	for _, n := range []int{64, 1024 + 8, 16384, 65536} {
		src, dst := make([]byte, n), make([]byte, n)
		check.Bench(b, impls[:2], fmt.Sprint("n=", n), n, func(fn optFn, N int) {
			for i := 0; i < N; i++ {
				fn(&xk[0], &tw, dst, src, false)
			}
		})
	}
}

// refXts is XTS (IEEE 1619, or GB/T 17964-2021 when gb) over refBlock as in
// gmsm's internal/cipher/xts; dec only changes the order of the tweaks of the
// last two blocks, the block function is the same (xk are decryption keys then).
func refXts(xk []uint32, tw [16]byte, src []byte, gb, dec bool) ([]byte, [16]byte) {
	dst := make([]byte, len(src))
	blk := func(d, s []byte, t [16]byte) {
		var x [16]byte
		for i := range x {
			x[i] = s[i] ^ t[i]
		}
		refBlock(xk, x[:], x[:])
		for i := range x {
			d[i] = x[i] ^ t[i]
		}
	}
	n, r := len(src)/16, len(src)%16
	bulk := n
	if dec && r != 0 {
		bulk--
	}
	for i := 0; i < bulk; i++ {
		blk(dst[16*i:], src[16*i:], tw)
		tw = refMul2(tw, gb)
	}
	if r == 0 {
		return dst, tw
	}
	last := 16 * (n - 1)
	var x [16]byte
	if !dec {
		copy(x[:], src[16*n:])
		copy(x[r:], dst[last+r:last+16])
		copy(dst[16*n:], dst[last:last+r])
		blk(dst[last:], x[:], tw)
		return dst, tw
	}
	blk(dst[last:], src[last:], refMul2(tw, gb))
	copy(x[:], src[16*n:])
	copy(x[r:], dst[last+r:last+16])
	copy(dst[16*n:], dst[last:last+r])
	blk(dst[last:], x[:], tw)
	return dst, tw
}

// refMul2 is gmsm's mul2Generic.
func refMul2(t [16]byte, gb bool) [16]byte {
	if !gb {
		lo, hi := binary.LittleEndian.Uint64(t[:]), binary.LittleEndian.Uint64(t[8:])
		c := hi >> 63
		hi = hi<<1 | lo>>63
		lo = lo<<1 ^ c*0x87
		binary.LittleEndian.PutUint64(t[:], lo)
		binary.LittleEndian.PutUint64(t[8:], hi)
		return t
	}
	hi, lo := binary.BigEndian.Uint64(t[:]), binary.BigEndian.Uint64(t[8:])
	c := lo & 1
	lo = lo>>1 | hi<<63
	hi = hi>>1 ^ c*0xE1<<56
	binary.BigEndian.PutUint64(t[:], hi)
	binary.BigEndian.PutUint64(t[8:], lo)
	return t
}

// A plain SM4 (GB/T 32907-2016) as the independent reference. The S-box is from
// emmansun/gmsm (MIT).
var refSbox = [256]byte{
	0xd6, 0x90, 0xe9, 0xfe, 0xcc, 0xe1, 0x3d, 0xb7, 0x16, 0xb6, 0x14, 0xc2, 0x28, 0xfb, 0x2c, 0x05,
	0x2b, 0x67, 0x9a, 0x76, 0x2a, 0xbe, 0x04, 0xc3, 0xaa, 0x44, 0x13, 0x26, 0x49, 0x86, 0x06, 0x99,
	0x9c, 0x42, 0x50, 0xf4, 0x91, 0xef, 0x98, 0x7a, 0x33, 0x54, 0x0b, 0x43, 0xed, 0xcf, 0xac, 0x62,
	0xe4, 0xb3, 0x1c, 0xa9, 0xc9, 0x08, 0xe8, 0x95, 0x80, 0xdf, 0x94, 0xfa, 0x75, 0x8f, 0x3f, 0xa6,
	0x47, 0x07, 0xa7, 0xfc, 0xf3, 0x73, 0x17, 0xba, 0x83, 0x59, 0x3c, 0x19, 0xe6, 0x85, 0x4f, 0xa8,
	0x68, 0x6b, 0x81, 0xb2, 0x71, 0x64, 0xda, 0x8b, 0xf8, 0xeb, 0x0f, 0x4b, 0x70, 0x56, 0x9d, 0x35,
	0x1e, 0x24, 0x0e, 0x5e, 0x63, 0x58, 0xd1, 0xa2, 0x25, 0x22, 0x7c, 0x3b, 0x01, 0x21, 0x78, 0x87,
	0xd4, 0x00, 0x46, 0x57, 0x9f, 0xd3, 0x27, 0x52, 0x4c, 0x36, 0x02, 0xe7, 0xa0, 0xc4, 0xc8, 0x9e,
	0xea, 0xbf, 0x8a, 0xd2, 0x40, 0xc7, 0x38, 0xb5, 0xa3, 0xf7, 0xf2, 0xce, 0xf9, 0x61, 0x15, 0xa1,
	0xe0, 0xae, 0x5d, 0xa4, 0x9b, 0x34, 0x1a, 0x55, 0xad, 0x93, 0x32, 0x30, 0xf5, 0x8c, 0xb1, 0xe3,
	0x1d, 0xf6, 0xe2, 0x2e, 0x82, 0x66, 0xca, 0x60, 0xc0, 0x29, 0x23, 0xab, 0x0d, 0x53, 0x4e, 0x6f,
	0xd5, 0xdb, 0x37, 0x45, 0xde, 0xfd, 0x8e, 0x2f, 0x03, 0xff, 0x6a, 0x72, 0x6d, 0x6c, 0x5b, 0x51,
	0x8d, 0x1b, 0xaf, 0x92, 0xbb, 0xdd, 0xbc, 0x7f, 0x11, 0xd9, 0x5c, 0x41, 0x1f, 0x10, 0x5a, 0xd8,
	0x0a, 0xc1, 0x31, 0x88, 0xa5, 0xcd, 0x7b, 0xbd, 0x2d, 0x74, 0xd0, 0x12, 0xb8, 0xe5, 0xb4, 0xb0,
	0x89, 0x69, 0x97, 0x4a, 0x0c, 0x96, 0x77, 0x7e, 0x65, 0xb9, 0xf1, 0x09, 0xc5, 0x6e, 0xc6, 0x84,
	0x18, 0xf0, 0x7d, 0xec, 0x3a, 0xdc, 0x4d, 0x20, 0x79, 0xee, 0x5f, 0x3e, 0xd7, 0xcb, 0x39, 0x48,
}

func refTau(x uint32) uint32 {
	return uint32(refSbox[x>>24])<<24 | uint32(refSbox[x>>16&0xff])<<16 | uint32(refSbox[x>>8&0xff])<<8 | uint32(refSbox[x&0xff])
}

// refBlock encrypts one block with the round keys xk.
func refBlock(xk []uint32, dst, src []byte) {
	var x [4]uint32
	for i := range x {
		x[i] = binary.BigEndian.Uint32(src[4*i:])
	}
	for i := 0; i < 32; i++ {
		b := refTau(x[1] ^ x[2] ^ x[3] ^ xk[i])
		x = [4]uint32{x[1], x[2], x[3], x[0] ^ b ^ bits.RotateLeft32(b, 2) ^ bits.RotateLeft32(b, 10) ^ bits.RotateLeft32(b, 18) ^ bits.RotateLeft32(b, 24)}
	}
	for i := range x {
		binary.BigEndian.PutUint32(dst[4*i:], x[3-i])
	}
}
