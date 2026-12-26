package sm4

import "testing"


// rcon table copied verbatim from upstream gmsm internal/sm4/asm_arm64.s DATA.
var rcon = [18]uint64{
	0x0A7FC3B6D5A01C69, 0x3045F98CEF9A2653, // m1l
	0xC35BF46CAF379800, 0x68F05FC7049C33AB, // m1h
	0x9A950A05FEF16E61, 0x0E019E916A65FAF5, // m2l
	0x892D69CD44E0A400, 0x2C88CC68E14501A5, // m2h
	0x0605040702010003, 0x0E0D0C0F0A09080B, // r08
	0x0504070601000302, 0x0D0C0F0E09080B0A, // r16
	0x0407060500030201, 0x0C0F0E0D080B0A09, // r24
	0x0B0E0104070A0D00, 0x0306090C0F020508, // inverse shift rows
	0x56aa3350a3b1bac6, 0xb27022dc677d9197, // fk
}


// DATA constants copied verbatim from upstream gmsm internal/sm4/asm_amd64.s.
var m1_low = [4]uint64{0x0A7FC3B6D5A01C69, 0x3045F98CEF9A2653, 0x0A7FC3B6D5A01C69, 0x3045F98CEF9A2653}
var m1_high = [4]uint64{0xC35BF46CAF379800, 0x68F05FC7049C33AB, 0xC35BF46CAF379800, 0x68F05FC7049C33AB}
var m2_low = [4]uint64{0x9A950A05FEF16E61, 0x0E019E916A65FAF5, 0x9A950A05FEF16E61, 0x0E019E916A65FAF5}
var m2_high = [4]uint64{0x892D69CD44E0A400, 0x2C88CC68E14501A5, 0x892D69CD44E0A400, 0x2C88CC68E14501A5}
var r08_mask = [4]uint64{0x0605040702010003, 0x0E0D0C0F0A09080B, 0x0605040702010003, 0x0E0D0C0F0A09080B}
var inverse_shift_rows = [4]uint64{0x0B0E0104070A0D00, 0x0306090C0F020508, 0x0B0E0104070A0D00, 0x0306090C0F020508}
var gfni_pre_matrix = [4]uint64{0xa7ac65de3de94796, 0xa7ac65de3de94796, 0xa7ac65de3de94796, 0xa7ac65de3de94796}
var gfni_post_matrix = [4]uint64{0x75f1228d6c1e85c9, 0x75f1228d6c1e85c9, 0x75f1228d6c1e85c9, 0x75f1228d6c1e85c9}

const BlockSize = 16



// SM4 reference implementation per GB/T 32907-2016. S-box copied verbatim
// from upstream emmansun/gmsm internal/sm4/const.go.

var useAVX2 = true
var useGFNI = false

var flip_mask = [2]uint64{0x0405060700010203, 0x0c0d0e0f08090a0b}
var bswap_mask = [2]uint64{0x08090a0b0c0d0e0f, 0x0001020304050607}
var nibble_mask = [2]uint64{0x0F0F0F0F0F0F0F0F, 0x0F0F0F0F0F0F0F0F}

var sm4Sbox = [256]byte{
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

var sm4FK = [4]uint32{0xa3b1bac6, 0x56aa3350, 0x677d9197, 0xb27022dc}

func rotl(x uint32, n int) uint32 { return x<<uint(n) | x>>(32-uint(n)) }

func sm4T(x uint32) uint32 {
	b0, b1, b2, b3 := sm4Sbox[x>>24], sm4Sbox[x>>16&0xff], sm4Sbox[x>>8&0xff], sm4Sbox[x&0xff]
	w := uint32(b0)<<24 | uint32(b1)<<16 | uint32(b2)<<8 | uint32(b3)
	return w ^ rotl(w, 2) ^ rotl(w, 10) ^ rotl(w, 18) ^ rotl(w, 24)
}

func sm4Tp(x uint32) uint32 {
	b0, b1, b2, b3 := sm4Sbox[x>>24], sm4Sbox[x>>16&0xff], sm4Sbox[x>>8&0xff], sm4Sbox[x&0xff]
	w := uint32(b0)<<24 | uint32(b1)<<16 | uint32(b2)<<8 | uint32(b3)
	return w ^ rotl(w, 13) ^ rotl(w, 23)
}

var sm4CK = func() [32]uint32 {
	var ck [32]uint32
	for i := 0; i < 32; i++ {
		a := byte((4*i+0)*7 % 256)
		b := byte((4*i+1)*7 % 256)
		c := byte((4*i+2)*7 % 256)
		d := byte((4*i+3)*7 % 256)
		ck[i] = uint32(a)<<24 | uint32(b)<<16 | uint32(c)<<8 | uint32(d)
	}
	return ck
}()

// expandKey computes the 32 round keys per GB/T 32907.
func expandKey(key []byte) [32]uint32 {
	var mk [4]uint32
	for i := 0; i < 4; i++ {
		mk[i] = uint32(key[4*i])<<24 | uint32(key[4*i+1])<<16 | uint32(key[4*i+2])<<8 | uint32(key[4*i+3])
		mk[i] ^= sm4FK[i]
	}
	var k [36]uint32
	copy(k[:4], mk[:])
	var xk [32]uint32
	for i := 0; i < 32; i++ {
		k[i+4] = k[i] ^ sm4Tp(k[i+1]^k[i+2]^k[i+3]^sm4CK[i])
		xk[i] = k[i+4]
	}
	return xk
}

func sm4EncryptBlock(xk *[32]uint32, src []byte) [16]byte {
	var x [36]uint32
	for i := 0; i < 4; i++ {
		x[i] = uint32(src[4*i])<<24 | uint32(src[4*i+1])<<16 | uint32(src[4*i+2])<<8 | uint32(src[4*i+3])
	}
	for i := 0; i < 32; i++ {
		x[i+4] = x[i] ^ sm4T(x[i+1]^x[i+2]^x[i+3]^xk[i])
	}
	var out [16]byte
	for i := 0; i < 4; i++ {
		v := x[35-i]
		out[4*i], out[4*i+1], out[4*i+2], out[4*i+3] = byte(v>>24), byte(v>>16), byte(v>>8), byte(v)
	}
	return out
}

func sm4DecryptBlock(xk *[32]uint32, src []byte) [16]byte {
	var rev [32]uint32
	for i := range rev {
		rev[i] = xk[31-i]
	}
	return sm4EncryptBlock(&rev, src)
}

// mul2Ref replicates upstream internal/cipher/xts mul2Generic.
func mul2Ref(tweak *[16]byte, isGB bool) {
	var carryIn byte
	if !isGB {
		for j := range tweak {
			carryOut := tweak[j] >> 7
			tweak[j] = (tweak[j] << 1) + carryIn
			carryIn = carryOut
		}
		if carryIn != 0 {
			tweak[0] ^= 0x87
		}
	} else {
		for j := range tweak {
			carryOut := (tweak[j] << 7) & 0x80
			tweak[j] = (tweak[j] >> 1) + carryIn
			carryIn = carryOut
		}
		if carryIn != 0 {
			tweak[15] ^= 0xE1
		}
	}
}

func fillBytes(b []byte, seed uint64) {
	for i := range b {
		seed = seed*6364136223846793005 + 1442695040888963407
		b[i] = byte(seed >> 33)
	}
}

func TestEncryptSm4EcbVector(t *testing.T) {
	// GB/T 32907 standard vector
	key := []byte{0x01, 0x23, 0x45, 0x67, 0x89, 0xab, 0xcd, 0xef, 0xfe, 0xdc, 0xba, 0x98, 0x76, 0x54, 0x32, 0x10}
	pt := append([]byte{}, key...)
	xk := expandKey(key)
	var dst [16]byte
	encryptSm4Ecb(&xk[0], dst[:], pt)
	want := []byte{0x68, 0x1e, 0xdf, 0x34, 0xd2, 0x06, 0x96, 0x5e, 0x86, 0xb3, 0xe9, 0x4f, 0x53, 0x6e, 0x42, 0x46}
	if !equalBytes(dst[:], want) {
		t.Fatalf("standard vector: got %x want %x", dst[:], want)
	}
	// cross-check against the pure Go reference
	ref := sm4EncryptBlock(&xk, pt)
	if !equalBytes(dst[:], ref[:]) {
		t.Fatalf("ref mismatch: asm %x ref %x", dst[:], ref[:])
	}
}

func TestEncryptSm4EcbBlocks(t *testing.T) {
	key := make([]byte, 16)
	fillBytes(key, 1)
	xk := expandKey(key)
	for _, n := range []int{16, 32, 64, 160} {
		src := make([]byte, n)
		fillBytes(src, uint64(n))
		dst := make([]byte, n)
		encryptSm4Ecb(&xk[0], dst, src)
		for blk := 0; blk < n/16; blk++ {
			ref := sm4EncryptBlock(&xk, src[blk*16:(blk+1)*16])
			if !equalBytes(dst[blk*16:(blk+1)*16], ref[:]) {
				t.Fatalf("n=%d block %d mismatch", n, blk)
			}
		}
	}
}

func equalBytes(a, b []byte) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func BenchmarkEncryptSm4Ecb(b *testing.B) {
	key := make([]byte, 16)
	fillBytes(key, 3)
	xk := expandKey(key)
	src := make([]byte, 64*1024)
	dst := make([]byte, 64*1024)
	b.SetBytes(int64(len(src)))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		encryptSm4Ecb(&xk[0], dst, src)
	}
}
