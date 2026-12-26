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

func uriLUT() [48]int8 {
	// Mirrors upstream enableDecodeAVX2 for the URL alphabet.
	c62, c63 := int8('-'), int8('_')
	tab := [48]int8{
		0, 63 - int8('/'), 62 - c62, 4, -65, -65, -71, -71,
		0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00,
		0x15, 0x11, 0x11, 0x11, 0x11, 0x11, 0x11, 0x11,
		0x11, 0x11, 0x13, 0x1B, 0x1B, 0x1B, 0x1B, 0x1B,
	}
	tab[(c62&15)+16] = 0x1A
	tab[(c63&15)+16] = 0x1A
	return tab
}



func TestDecodeAVX2URI(t *testing.T) {
	rng := rand.New(rand.NewSource(2837210))
	uriEnc := stdb64.RawURLEncoding
	for i := 0; i < 8; i++ {
		raw := make([]byte, 72)
		rng.Read(raw)
		// URLEncoding maps +/ to -_; keep length multiple of 4 without padding
		src := make([]byte, uriEnc.EncodedLen(len(raw)))
		uriEnc.Encode(src, raw)
		dst := make([]byte, 128)
		ul := uriLUT()
		d, s := decodeAVX2URI(dst, src, &ul[0])
		if s <= 0 || s > len(src) || d <= 0 || d > len(dst) {
			t.Fatalf("case %d: d=%d s=%d out of range", i, d, s)
		}
		want, err := uriEnc.DecodeString(string(src[:s]))
		if err != nil {
			t.Fatalf("case %d: stdlib decode of prefix failed: %v", i, err)
		}
		if string(dst[:d]) != string(want) {
			t.Fatalf("case %d: got %q want %q (d=%d s=%d)", i, dst[:d], want, d, s)
		}
	}
}



func BenchmarkDecodeAVX2URI(b *testing.B) {
	src := []byte(stdb64.RawURLEncoding.EncodeToString(make([]byte, 72)))
	dst := make([]byte, 128)
	ul := uriLUT()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		decodeAVX2URI(dst, src, &ul[0])
	}
}
