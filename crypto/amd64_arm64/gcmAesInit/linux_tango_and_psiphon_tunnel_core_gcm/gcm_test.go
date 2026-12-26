//go:build amd64 || arm64

// Test of the GCM product-table initialiser gcmAesInit. The test calls the
// real assembly kernel and compares the full 256-byte productTable byte for
// byte against an independent mathematical reference built from crypto/aes:
//
//   - H = AES_K(0), computed through the public crypto/aes API;
//   - field arithmetic in GF(2^128) with the GCM bit order and polynomial
//     x^128 + x^7 + x^2 + x + 1 (NIST SP 800-38D);
//   - the kernel stores each 16-byte entry byte-reversed. Its "H * 2" step
//     is multiplication by x^{-1} in the GCM field, so the eight even entries
//     at offsets 224, 192, ..., 0 hold reverse(H^k * x^{-1}) for k = 1..8.
//     The odd follower at offset+16 is the Karatsuba pre-computation
//     entry XOR swapQwords(entry);
//   - arm64 stores the two 64-bit lanes of each entry in the opposite order
//     from amd64: VREV64 reverses bytes within 8-byte lanes, while amd64
//     PSHUFB reverses the whole 16-byte register. The expected table is
//     therefore transformed by swapping the 8-byte halves of every 16-byte
//     entry on arm64.
package gcm

import (
	"crypto/aes"
	"encoding/binary"
	"math/rand"
	"runtime"
	"testing"
)

// gmulGF multiplies in GF(2^8) modulo x^8+x^4+x^3+x+1 (AES S-box arithmetic).
func gmulGF(a, b byte) byte {
	var p byte
	for i := 0; i < 8; i++ {
		if b&1 != 0 {
			p ^= a
		}
		hi := a & 0x80
		a <<= 1
		if hi != 0 {
			a ^= 0x1b
		}
		b >>= 1
	}
	return p
}

var sbox = [256]byte{
	0x63, 0x7c, 0x77, 0x7b, 0xf2, 0x6b, 0x6f, 0xc5, 0x30, 0x01, 0x67, 0x2b, 0xfe, 0xd7, 0xab, 0x76,
	0xca, 0x82, 0xc9, 0x7d, 0xfa, 0x59, 0x47, 0xf0, 0xad, 0xd4, 0xa2, 0xaf, 0x9c, 0xa4, 0x72, 0xc0,
	0xb7, 0xfd, 0x93, 0x26, 0x36, 0x3f, 0xf7, 0xcc, 0x34, 0xa5, 0xe5, 0xf1, 0x71, 0xd8, 0x31, 0x15,
	0x04, 0xc7, 0x23, 0xc3, 0x18, 0x96, 0x05, 0x9a, 0x07, 0x12, 0x80, 0xe2, 0xeb, 0x27, 0xb2, 0x75,
	0x09, 0x83, 0x2c, 0x1a, 0x1b, 0x6e, 0x5a, 0xa0, 0x52, 0x3b, 0xd6, 0xb3, 0x29, 0xe3, 0x2f, 0x84,
	0x53, 0xd1, 0x00, 0xed, 0x20, 0xfc, 0xb1, 0x5b, 0x6a, 0xcb, 0xbe, 0x39, 0x4a, 0x4c, 0x58, 0xcf,
	0xd0, 0xef, 0xaa, 0xfb, 0x43, 0x4d, 0x33, 0x85, 0x45, 0xf9, 0x02, 0x7f, 0x50, 0x3c, 0x9f, 0xa8,
	0x51, 0xa3, 0x40, 0x8f, 0x92, 0x9d, 0x38, 0xf5, 0xbc, 0xb6, 0xda, 0x21, 0x10, 0xff, 0xf3, 0xd2,
	0xcd, 0x0c, 0x13, 0xec, 0x5f, 0x97, 0x44, 0x17, 0xc4, 0xa7, 0x7e, 0x3d, 0x64, 0x5d, 0x19, 0x73,
	0x60, 0x81, 0x4f, 0xdc, 0x22, 0x2a, 0x90, 0x88, 0x46, 0xee, 0xb8, 0x14, 0xde, 0x5e, 0x0b, 0xdb,
	0xe0, 0x32, 0x3a, 0x0a, 0x49, 0x06, 0x24, 0x5c, 0xc2, 0xd3, 0xac, 0x62, 0x91, 0x95, 0xe4, 0x79,
	0xe7, 0xc8, 0x37, 0x6d, 0x8d, 0xd5, 0x4e, 0xa9, 0x6c, 0x56, 0xf4, 0xea, 0x65, 0x7a, 0xae, 0x08,
	0xba, 0x78, 0x25, 0x2e, 0x1c, 0xa6, 0xb4, 0xc6, 0xe8, 0xdd, 0x74, 0x1f, 0x4b, 0xbd, 0x8b, 0x8a,
	0x70, 0x3e, 0xb5, 0x66, 0x48, 0x03, 0xf6, 0x0e, 0x61, 0x35, 0x57, 0xb9, 0x86, 0xc1, 0x1d, 0x9e,
	0xe1, 0xf8, 0x98, 0x11, 0x69, 0xd9, 0x8e, 0x94, 0x9b, 0x1e, 0x87, 0xe9, 0xce, 0x55, 0x28, 0xdf,
	0x8c, 0xa1, 0x89, 0x0d, 0xbf, 0xe6, 0x42, 0x68, 0x41, 0x99, 0x2d, 0x0f, 0xb0, 0x54, 0xbb, 0x16,
}

// aesKeySchedule computes the FIPS-197 round-key bytes for an AES-128/192/256
// key and loads them as little-endian uint32 words. Go's crypto/aes stores the
// same round-key byte stream in memory on amd64 and arm64 (verified against
// aes.NewCipher on both architectures), which is what the kernel reads.
func aesKeySchedule(key []byte) []uint32 {
	nk := len(key) / 4
	nr := nk + 6
	nwords := 4 * (nr + 1)
	b := make([]byte, 4*nwords)
	copy(b, key)
	rcon := byte(1)
	for i := nk; i < nwords; i++ {
		var t [4]byte
		copy(t[:], b[4*(i-1):4*i])
		if i%nk == 0 {
			t = [4]byte{t[1], t[2], t[3], t[0]} // RotWord
			for j := range t {
				t[j] = sbox[t[j]]
			}
			t[0] ^= rcon
			rcon = gmulGF(rcon, 2)
		} else if nk > 6 && i%nk == 4 {
			for j := range t {
				t[j] = sbox[t[j]]
			}
		}
		for j := 0; j < 4; j++ {
			b[4*i+j] = b[4*(i-nk)+j] ^ t[j]
		}
	}
	ks := make([]uint32, nwords)
	for i := range ks {
		ks[i] = binary.LittleEndian.Uint32(b[4*i:])
	}
	return ks
}

// fe is the stdlib GHASH field-element convention: big-endian bit order, so
// the coefficient of x^0 is the top bit of low and x^127 is the low bit of high.
type fe struct{ low, high uint64 }

func feFromBlock(b []byte) fe {
	return fe{binary.BigEndian.Uint64(b[0:8]), binary.BigEndian.Uint64(b[8:16])}
}

func feToBlock(x fe) [16]byte {
	var b [16]byte
	binary.BigEndian.PutUint64(b[0:8], x.low)
	binary.BigEndian.PutUint64(b[8:16], x.high)
	return b
}

func feAdd(x, y fe) fe { return fe{x.low ^ y.low, x.high ^ y.high} }

// feDouble multiplies by x in GF(2^128) modulo x^128+x^7+x^2+x+1.
func feDouble(x fe) fe {
	msbSet := x.high&1 == 1
	var d fe
	d.high = x.high>>1 | x.low<<63
	d.low = x.low >> 1
	if msbSet {
		d.low ^= 0xe100000000000000
	}
	return d
}

// feMul is a schoolbook GF(2^128) multiply (Horner over the coefficients of
// y from x^127 down to x^0).
func feMul(a, y fe) fe {
	var r fe
	for exp := 127; exp >= 0; exp-- {
		r = feDouble(r)
		var bit bool
		if exp >= 64 {
			bit = y.high&(uint64(1)<<uint(127-exp)) != 0
		} else {
			bit = y.low&(uint64(1)<<uint(63-exp)) != 0
		}
		if bit {
			r = feAdd(r, a)
		}
	}
	return r
}

// feMulXInv multiplies by x^{-1}, the inverse of feDouble.
func feMulXInv(y fe) fe {
	msb := y.low >> 63
	xHigh := y.high<<1 | msb
	low := y.low
	if msb != 0 {
		low ^= 0xe100000000000000
	}
	xLow := low<<1 | y.high>>63
	return fe{xLow, xHigh}
}

// gcmProductTableReference builds the 256-byte productTable expected from
// gcmAesInit using only crypto/aes and GF(2^128) arithmetic.
func gcmProductTableReference(t *testing.T, key []byte) [256]byte {
	t.Helper()
	c, err := aes.NewCipher(key)
	if err != nil {
		t.Fatalf("aes.NewCipher: %v", err)
	}
	var zero, hBlock [16]byte
	c.Encrypt(hBlock[:], zero[:])
	h := feFromBlock(hBlock[:])

	var table [256]byte
	pow := fe{0x8000000000000000, 0} // multiplicative identity (block 0x80...0)
	for k := 1; k <= 8; k++ {
		pow = feMul(pow, h)
		entry := feToBlock(feMulXInv(pow))
		var rev [16]byte
		for i := 0; i < 16; i++ {
			rev[i] = entry[15-i]
		}
		off := 256 - 32*k
		copy(table[off:off+16], rev[:])
		// Karatsuba pre-computation: rev XOR swapQwords(rev), both halves equal.
		for i := 0; i < 8; i++ {
			v := rev[i] ^ rev[i+8]
			table[off+16+i] = v
			table[off+24+i] = v
		}
	}
	if runtime.GOARCH == "arm64" {
		for off := 0; off < 256; off += 16 {
			var tmp [8]byte
			copy(tmp[:], table[off:off+8])
			copy(table[off:off+8], table[off+8:off+16])
			copy(table[off+8:off+16], tmp[:])
		}
	}
	return table
}

func TestGcmAesInitTable(t *testing.T) {
	prng := rand.New(rand.NewSource(42))
	var keys [][]byte
	for _, n := range []int{16, 24, 32} {
		// FIPS-197 appendix key, all-zero key and all-ones key.
		seq := make([]byte, n)
		for i := range seq {
			seq[i] = byte(i)
		}
		keys = append(keys, seq, make([]byte, n), bytesRepeat(0xff, n))
		// Three deterministic random keys per key size.
		for r := 0; r < 3; r++ {
			k := make([]byte, n)
			for i := range k {
				k[i] = byte(prng.Intn(256))
			}
			keys = append(keys, k)
		}
	}
	for _, key := range keys {
		ks := aesKeySchedule(key)
		var got [256]byte
		gcmAesInit(&got, ks)
		want := gcmProductTableReference(t, key)
		if got != want {
			for i := 0; i < 256; i++ {
				if got[i] != want[i] {
					t.Fatalf("key=%x (len %d): table[%d] = %#02x, want %#02x\ngot  = %x\nwant = %x",
						key, len(key), i, got[i], want[i], got[:], want[:])
				}
			}
		}
	}
}

func bytesRepeat(b byte, n int) []byte {
	s := make([]byte, n)
	for i := range s {
		s[i] = b
	}
	return s
}

func BenchmarkGcmAesInit(b *testing.B) {
	var table [256]byte
	ks := aesKeySchedule(make([]byte, 16))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		gcmAesInit(&table, ks)
	}
}
