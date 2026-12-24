package base64

import (
	stdb64 "encoding/base64"
	"math/rand"
	"testing"
)

// LUTs are constructed exactly as upstream segmentio/asm base64_amd64.go
// enableEncodeAVX2 / enableDecodeAVX2 do for the standard alphabet.
const stdAlphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/"


func decLUT() [48]int8 {
	c62, c63 := int8(stdAlphabet[62]), int8(stdAlphabet[63])
	tab := [48]int8{
		0, 63 - c63, 62 - c62, 4, -65, -65, -71, -71,
		0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00,
		0x15, 0x11, 0x11, 0x11, 0x11, 0x11, 0x11, 0x11,
		0x11, 0x11, 0x13, 0x1B, 0x1B, 0x1B, 0x1B, 0x1B,
	}
	tab[(c62&15)+16] = 0x1A
	tab[(c63&15)+16] = 0x1A
	return tab
}



func TestDecodeAVX2(t *testing.T) {
	rng := rand.New(rand.NewSource(2837209))
	for i := 0; i < 8; i++ {
		raw := make([]byte, 72)
		rng.Read(raw)
		src := []byte(stdb64.StdEncoding.EncodeToString(raw))
		dst := make([]byte, 128)
		dl := decLUT()
		d, s := decodeAVX2(dst, src, &dl[0])
		// One asm call consumes a prefix; upstream wrapper decodes the rest
		// with encoding/base64. Assert exact prefix agreement.
		if s <= 0 || s > len(src) || d <= 0 || d > len(dst) {
			t.Fatalf("case %d: d=%d s=%d out of range", i, d, s)
		}
		want, err := stdb64.StdEncoding.DecodeString(string(src[:s]))
		if err != nil {
			t.Fatalf("case %d: stdlib decode of prefix failed: %v", i, err)
		}
		if string(dst[:d]) != string(want) {
			t.Fatalf("case %d: got %q want %q (d=%d s=%d)", i, dst[:d], want, d, s)
		}
	}
}



func BenchmarkDecodeAVX2(b *testing.B) {
	src := []byte(stdb64.StdEncoding.EncodeToString(make([]byte, 72)))
	dst := make([]byte, 128)
	dl := decLUT()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		decodeAVX2(dst, src, &dl[0])
	}
}

