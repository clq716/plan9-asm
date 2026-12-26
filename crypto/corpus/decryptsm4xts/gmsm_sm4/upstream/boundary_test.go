package sm4

import (
	"bytes"
	"testing"
)

// TestBoundaryInputs covers every length from one block to 40 blocks, including ciphertext stealing.
func TestBoundaryInputs(t *testing.T) {
	key := make([]byte, 16)
	fillBytes(key, 5)
	xk := expandKey(key)
	var reversed [32]uint32
	for i := range reversed {
		reversed[i] = xk[31-i]
	}
	crypt := func(dst, src []byte, tweak [16]byte) {
		var block [16]byte
		for i := range block {
			block[i] = src[i] ^ tweak[i]
		}
		block = sm4DecryptBlock(&xk, block[:])
		for i := range block {
			dst[i] = block[i] ^ tweak[i]
		}
	}
	for n := 16; n <= 40*16; n++ {
		for _, isGB := range []bool{false, true} {
			src, dst := make([]byte, n), bytes.Repeat([]byte{0xa5}, n+32)
			fillBytes(src, uint64(n)+3)
			var tweak [16]byte
			fillBytes(tweak[:], uint64(n)+4)
			want, tw, full, tail := bytes.Clone(dst), tweak, n&^15, n&15
			if tail != 0 {
				full -= 16
			}
			for i := 0; i < full; i += 16 {
				crypt(want[i:], src[i:i+16], tw)
				mul2Ref(&tw, isGB)
			}
			if tail != 0 {
				full += 16
				// Decryption uses the last two tweaks in swapped order.
				next := tw
				mul2Ref(&next, isGB)
				crypt(want[full-16:], src[full-16:full], next)
				var last [16]byte
				copy(last[:], want[full-16:full])
				copy(want[full:n], last[:tail])
				copy(last[:], src[full:])
				crypt(want[full-16:], last[:], tw)
			}
			decryptSm4Xts(&reversed[0], &tweak, dst[:n], src, isGB)
			if !bytes.Equal(dst, want) {
				t.Fatalf("n=%d isGB=%v: wrong output or write past the end", n, isGB)
			}
			if tail == 0 && tweak != tw {
				t.Fatalf("n=%d isGB=%v: tweak=%x want %x", n, isGB, tweak, tw)
			}
		}
	}
}
