package hexutil

import (
	"encoding/hex"
	"math/rand"
	"testing"
)

// decodeHexRef mirrors upstream hex_asm.go decodeHex: whole 32-character
// blocks are decoded by decodeBlocks, which returns the number of characters
// decoded (32 per block) and stops before the first block with a non-hex
// character; the remaining input is left for encoding/hex.
func runBlock(dst, src []byte, blocks int) int {
	return decodeBlocks(&dst[0], &src[0], blocks)
}

func TestDecodeBlocks(t *testing.T) {
	rng := rand.New(rand.NewSource(2837309))
	for _, nblocks := range []int{1, 2, 3, 5, 8} {
		raw := make([]byte, nblocks*16)
		rng.Read(raw)
		// Upper-case hex: 32 chars per block, so blocks == nblocks and the
		// returned chars must be 32*nblocks.
		hs := []byte(hex.EncodeToString(raw))
		upper := make([]byte, len(hs))
		for i, c := range hs {
			if c >= 'a' && c <= 'f' {
				c -= 'a' - 'A'
			}
			upper[i] = c
		}
		src := make([]byte, len(upper)+4)
		copy(src, upper)
		for i := len(upper); i < len(src); i++ {
			src[i] = 0xEE
		}
		dst := make([]byte, nblocks*16+8)
		for i := range dst {
			dst[i] = 0xCC
		}
		chars := decodeBlocks(&dst[0], &src[0], nblocks)
		if chars != 32*nblocks {
			t.Fatalf("nblocks=%d: chars=%d want %d", nblocks, chars, 32*nblocks)
		}
		// Compare output of the length implied by the consumed chars.
		if string(dst[:chars/2]) != string(raw) {
			t.Fatalf("nblocks=%d: decoded %x want %x", nblocks, dst[:chars/2], raw)
		}
		for i := chars / 2; i < len(dst); i++ {
			if dst[i] != 0xCC {
				t.Fatalf("nblocks=%d: dst tail byte %d overwritten: %#x", nblocks, i, dst[i])
			}
		}
		for i := 32 * nblocks; i < len(src); i++ {
			if src[i] != 0xEE {
				t.Fatalf("src tail byte %d modified", i)
			}
		}
	}

	// Mixed case valid block followed by a block containing a non-hex char:
	// decodeBlocks must stop before the bad block and return only the chars of
	// the valid prefix, leaving the destination tail untouched.
	raw := make([]byte, 32)
	rng.Read(raw)
	hs := []byte(hex.EncodeToString(raw)) // 64 chars = 2 blocks
	hs[10] = 'a'
	for i := 0; i < 32; i++ {
		if hs[i] >= 'a' && hs[i] <= 'f' {
			hs[i] -= 'a' - 'A'
		}
	}
	bad := []byte("0123456789abcdef0123456789abcdeZ") // second block has 'Z'
	src := append(append([]byte{}, hs...), bad...)
	dst := make([]byte, len(raw)+8)
	for i := range dst {
		dst[i] = 0xDD
	}
	chars := decodeBlocks(&dst[0], &src[0], 3)
	if chars != 64 {
		t.Fatalf("mixed blocks: chars=%d want 64", chars)
	}
	wantFirst, err := hex.DecodeString(string(hs))
	if err != nil {
		t.Fatalf("bad test prefix: %v", err)
	}
	if string(dst[:32]) != string(wantFirst[:32]) {
		t.Fatalf("mixed blocks: decoded prefix %x want %x", dst[:32], wantFirst)
	}
	for i := 32; i < len(dst); i++ {
		if dst[i] != 0xDD {
			t.Fatalf("mixed blocks: dst tail byte %d overwritten: %#x", i, dst[i])
		}
	}

	// First block invalid: 0 chars consumed and nothing written.
	dst2 := make([]byte, 24)
	for i := range dst2 {
		dst2[i] = 0xAB
	}
	badSrc := []byte("zzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzz")
	chars = decodeBlocks(&dst2[0], &badSrc[0], 1)
	if chars != 0 {
		t.Fatalf("invalid first block: chars=%d want 0", chars)
	}
	for i := range dst2 {
		if dst2[i] != 0xAB {
			t.Fatalf("invalid first block: dst[%d] overwritten", i)
		}
	}
}

func BenchmarkDecodeBlocks(b *testing.B) {
	raw := make([]byte, 32*8)
	for i := range raw {
		raw[i] = byte(i * 7)
	}
	src := []byte(hex.EncodeToString(raw))
	dst := make([]byte, 32*8)
	b.SetBytes(int64(len(dst)))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		decodeBlocks(&dst[0], &src[0], 8)
	}
}
