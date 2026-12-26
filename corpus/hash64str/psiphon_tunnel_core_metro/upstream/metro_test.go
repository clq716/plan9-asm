//go:build amd64 && gc && !purego && !noasm

// Differential test of the assembly Hash64Str against the pure Go reference
// ported from the upstream dgryski/go-metro metro64.go Hash64 (MetroHash64,
// v1.1), plus hardcoded vectors produced by that same reference.
package metro

import (
	"encoding/binary"
	"math/bits"
	"math/rand"
	"testing"
)

// refHash64 is the pure Go MetroHash64 reference (from upstream metro64.go).
func refHash64(buffer []byte, seed uint64) uint64 {
	const (
		k0 = 0xD6D018F5
		k1 = 0xA2AA033B
		k2 = 0x62992FC1
		k3 = 0x30BC5B29
	)
	ptr := buffer
	hash := (seed + k2) * k0
	if len(ptr) >= 32 {
		v0, v1, v2, v3 := hash, hash, hash, hash
		for len(ptr) >= 32 {
			v0 += binary.LittleEndian.Uint64(ptr[:8]) * k0
			v0 = bits.RotateLeft64(v0, -29) + v2
			v1 += binary.LittleEndian.Uint64(ptr[8:16]) * k1
			v1 = bits.RotateLeft64(v1, -29) + v3
			v2 += binary.LittleEndian.Uint64(ptr[16:24]) * k2
			v2 = bits.RotateLeft64(v2, -29) + v0
			v3 += binary.LittleEndian.Uint64(ptr[24:32]) * k3
			v3 = bits.RotateLeft64(v3, -29) + v1
			ptr = ptr[32:]
		}
		v2 ^= bits.RotateLeft64(((v0+v3)*k0)+v1, -37) * k1
		v3 ^= bits.RotateLeft64(((v1+v2)*k1)+v0, -37) * k0
		v0 ^= bits.RotateLeft64(((v0+v2)*k0)+v3, -37) * k1
		v1 ^= bits.RotateLeft64(((v1+v3)*k1)+v2, -37) * k0
		hash += v0 ^ v1
	}
	if len(ptr) >= 16 {
		v0 := hash + (binary.LittleEndian.Uint64(ptr[:8]) * k2)
		v0 = bits.RotateLeft64(v0, -29) * k3
		v1 := hash + (binary.LittleEndian.Uint64(ptr[8:16]) * k2)
		v1 = bits.RotateLeft64(v1, -29) * k3
		v0 ^= bits.RotateLeft64(v0*k0, -21) + v1
		v1 ^= bits.RotateLeft64(v1*k3, -21) + v0
		hash += v1
		ptr = ptr[16:]
	}
	if len(ptr) >= 8 {
		hash += binary.LittleEndian.Uint64(ptr[:8]) * k3
		ptr = ptr[8:]
		hash ^= bits.RotateLeft64(hash, -55) * k1
	}
	if len(ptr) >= 4 {
		hash += uint64(binary.LittleEndian.Uint32(ptr[:4])) * k3
		hash ^= bits.RotateLeft64(hash, -26) * k1
		ptr = ptr[4:]
	}
	if len(ptr) >= 2 {
		hash += uint64(binary.LittleEndian.Uint16(ptr[:2])) * k3
		ptr = ptr[2:]
		hash ^= bits.RotateLeft64(hash, -48) * k1
	}
	if len(ptr) >= 1 {
		hash += uint64(ptr[0]) * k3
		hash ^= bits.RotateLeft64(hash, -37) * k1
	}
	hash ^= bits.RotateLeft64(hash, -28)
	hash *= k0
	hash ^= bits.RotateLeft64(hash, -29)
	return hash
}

func metroData(n int, seed int64) (string, []byte) {
	prng := rand.New(rand.NewSource(seed))
	b := make([]byte, n)
	for i := range b {
		b[i] = byte(prng.Intn(256))
	}
	return string(b), b
}

func TestHash64StrDifferential(t *testing.T) {
	for n := 0; n <= 140; n++ {
		s, b := metroData(n, int64(n)*17+1)
		for _, seed := range []uint64{0, 1, 42, 0xdeadbeef} {
			want := refHash64(b, seed)
			if got := Hash64Str(s, seed); got != want {
				t.Fatalf("Hash64Str(len=%d,seed=%d) = %#x, want %#x", n, seed, got, want)
			}
		}
	}
}

// TestHash64StrFixedVectors: expected values produced by the ported reference.
func TestHash64StrFixedVectors(t *testing.T) {
	cases := []struct {
		s    string
		seed uint64
		want uint64
	}{
		{"", 0, 0x705fb008071e967d},
		{"abcdefg", 0, 0x7f9c04f100e3a6fc},
		{string([]byte{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15,
			16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31,
			32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47,
			48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63}), 42, 0x538748c885fa5c7e},
	}
	for i, c := range cases {
		if got := Hash64Str(c.s, c.seed); got != c.want {
			t.Errorf("case %d: got %#x, want %#x", i, got, c.want)
		}
	}
}

func TestHash64StrSeedAndLengthSensitivity(t *testing.T) {
	s, _ := metroData(64, 7)
	if Hash64Str(s, 1) == Hash64Str(s, 2) {
		t.Error("different seeds produced identical hashes")
	}
	if Hash64Str(s+"x", 1) == Hash64Str(s, 1) {
		t.Error("different lengths produced identical hashes")
	}
}

func BenchmarkHash64Str(b *testing.B) {
	s := string(make([]byte, 256))
	for i := 0; i < b.N; i++ {
		Hash64Str(s, 0)
	}
}
