package utf8

import (
	"math/rand"
	"testing"
	"unicode/utf8"
)

// upstream utf8/valid.go: Validation bit 0 = valid UTF-8, bit 1 = ASCII only
// (ASCII implies UTF-8): 0 invalid, 1 UTF-8, 3 ASCII. The asm entry point is
// the >=32B fast path of Validate.
func refValidate(p []byte) byte {
	ascii := true
	for _, b := range p {
		if b >= 0x80 {
			ascii = false
			break
		}
	}
	if ascii {
		return 3
	}
	if utf8.Valid(p) {
		return 1
	}
	return 0
}

func TestValidateAvx(t *testing.T) {
	rng := rand.New(rand.NewSource(450))
	for iter := 0; iter < 200; iter++ {
		n := 32 + rng.Intn(200)
		buf := make([]byte, n)
		switch iter % 3 {
		case 0: // pure ASCII
			for i := range buf {
				buf[i] = byte(rng.Intn(128))
			}
		case 1: // random bytes (often invalid)
			rng.Read(buf)
		case 2: // valid multi-byte UTF-8 mixed with ASCII
			s := make([]rune, 0, n)
			for len(s) < n {
				s = append(s, []rune("abcé漢😀")...)
			}
			copy(buf, string(s))
		}
		got := validateAvx(buf)
		want := refValidate(buf)
		if got != want {
			t.Fatalf("iter %d n=%d: got %d want %d (buf head=%x)", iter, n, got, want, buf[:16])
		}
	}
	// fixed vectors (all >= 32 bytes)
	ascii := []byte("hello world this is plain ASCII text!!")
	if got := validateAvx(ascii); got != 3 {
		t.Fatalf("ascii: got %d", got)
	}
	utf := append([]byte("héllo wörld this is ütf-8 text!!"), []byte("漢字カナ😀")...)
	if got := validateAvx(utf); got != 1 {
		t.Fatalf("utf8: got %d", got)
	}
	bad := append([]byte("hello world this is plain ASCII text"), 0xff)
	bad = append(bad, []byte(" and more bytes here")...)
	if got := validateAvx(bad); got != 0 {
		t.Fatalf("invalid: got %d", got)
	}
}

func BenchmarkValidateAvx(b *testing.B) {
	buf := make([]byte, 4096)
	rng := rand.New(rand.NewSource(451))
	for i := range buf {
		buf[i] = byte(rng.Intn(128))
	}
	b.SetBytes(4096)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		validateAvx(buf)
	}
}
