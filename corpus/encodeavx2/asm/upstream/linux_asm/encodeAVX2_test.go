package base64

import (
	stdb64 "encoding/base64"
	"math/rand"
	"testing"
)

// LUTs are constructed exactly as upstream segmentio/asm base64_amd64.go
// enableEncodeAVX2 / enableDecodeAVX2 do for the standard alphabet.
const stdAlphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/"

func encLUT() [32]int8 {
	tab := [32]int8{int8(stdAlphabet[0]), int8(stdAlphabet[26]) - 26}
	for i, ch := range stdAlphabet[52:] {
		tab[2+i] = int8(ch) - 52 - int8(i)
	}
	return tab
}



func TestEncodeAVX2(t *testing.T) {
	rng := rand.New(rand.NewSource(2837208))
	for i := 0; i < 8; i++ {
		raw := make([]byte, 96)
		rng.Read(raw)
		src := make([]byte, 128) // encode reads 128 bytes of src? no: reads len(src)
		copy(src, raw)
		src = raw
		dst := make([]byte, 160)
		el := encLUT()
		d, s := encodeAVX2(dst, src, &el[0])
		// One asm call consumes a prefix; the upstream wrapper falls back to
		// encoding/base64 for the remainder. Assert exact prefix agreement.
		if s <= 0 || s > len(src) || d <= 0 || d > len(dst) {
			t.Fatalf("case %d: d=%d s=%d out of range", i, d, s)
		}
		want := stdb64.StdEncoding.EncodeToString(src[:s])
		if string(dst[:d]) != want {
			t.Fatalf("case %d: got %q want %q (d=%d s=%d)", i, dst[:d], want, d, s)
		}
	}
}



func BenchmarkEncodeAVX2(b *testing.B) {
	src := make([]byte, 96)
	dst := make([]byte, 160)
	el := encLUT()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		encodeAVX2(dst, src, &el[0])
	}
}


