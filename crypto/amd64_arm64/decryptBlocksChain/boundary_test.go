package sm4

import (
	"bytes"
	"testing"
)

// TestBoundaryInputs covers every block count up to 40 and checks the chaining value left in iv.
func TestBoundaryInputs(t *testing.T) {
	key := make([]byte, 16)
	fillBytes(key, 5)
	xk := expandKey(key)
	var reversed [32]uint32
	for i := range reversed {
		reversed[i] = xk[31-i]
	}
	for n := 16; n <= 40*16; n += 16 {
		src, dst, iv := make([]byte, n), bytes.Repeat([]byte{0xa5}, n+32), make([]byte, 16)
		fillBytes(src, uint64(n)+3)
		fillBytes(iv, uint64(n)+4)
		want, previous := bytes.Clone(dst), bytes.Clone(iv)
		for i := 0; i < n; i += 16 {
			block := sm4DecryptBlock(&xk, src[i:i+16])
			for j := range block {
				want[i+j] = block[j] ^ previous[j]
			}
			previous = src[i : i+16]
		}
		decryptBlocksChain(&reversed[0], dst[:n], src, &iv[0])
		if !bytes.Equal(dst, want) {
			t.Fatalf("n=%d: wrong output or write past the end", n)
		}
		if !bytes.Equal(iv, src[n-16:]) {
			t.Fatalf("n=%d: iv=%x want %x", n, iv, src[n-16:])
		}
	}
}
