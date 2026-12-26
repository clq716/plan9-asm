package sm4

import (
	"bytes"
	"testing"
)

// TestBoundaryInputs covers every block count up to 40, so each batch size and remainder is used.
func TestBoundaryInputs(t *testing.T) {
	key := make([]byte, 16)
	fillBytes(key, 5)
	xk := expandKey(key)
	for n := 16; n <= 40*16; n += 16 {
		src, dst := make([]byte, n), bytes.Repeat([]byte{0xa5}, n+32)
		fillBytes(src, uint64(n)+3)
		want := bytes.Clone(dst)
		for i := 0; i < n; i += 16 {
			block := sm4EncryptBlock(&xk, src[i:i+16])
			copy(want[i:], block[:])
		}
		encryptSm4Ecb(&xk[0], dst[:n], src)
		if !bytes.Equal(dst, want) {
			t.Fatalf("n=%d: wrong output or write past the end", n)
		}
	}
}
