//go:build arm64 || plan9_record

package utf8

import (
	"fmt"
	"math/rand/v2"
	"strings"
	"testing"
	"unicode/utf8"

	"plan9asm/internal/golden"
)

type portFn = func(p []byte) byte

// refValidate decodes one character after the other, by the definition of UTF-8.
func refValidate(p []byte) byte {
	ascii := true
	for i := 0; i < len(p); {
		c, n, r, low := p[i], 1, rune(p[i]), rune(0)
		switch {
		case c < 0x80:
			i++
			continue
		case c&0xe0 == 0xc0:
			n, r, low = 2, rune(c&0x1f), 0x80
		case c&0xf0 == 0xe0:
			n, r, low = 3, rune(c&0xf), 0x800
		case c&0xf8 == 0xf0:
			n, r, low = 4, rune(c&7), 0x10000
		default:
			return 0
		}
		ascii = false
		if i+n > len(p) {
			return 0
		}
		for _, c := range p[i+1 : i+n] {
			if c&0xc0 != 0x80 {
				return 0
			}
			r = r<<6 | rune(c&0x3f)
		}
		if r < low || r > 0x10ffff || 0xd800 <= r && r <= 0xdfff {
			return 0
		}
		i += n
	}
	if ascii {
		return 3
	}
	return 1
}

// portPieces are the limits of every class of characters, valid and invalid.
var portPieces = []string{
	"\x00", "\x7f", "\xc2\x80", "\xdf\xbf", "\xe0\xa0\x80", "\xe0\xbf\xbf", "\xe1\x80\x80", "\xec\xbf\xbf", "\xed\x80\x80",
	"\xed\x9f\xbf", "\xee\x80\x80", "\xef\xbf\xbf", "\xf0\x90\x80\x80", "\xf0\xbf\xbf\xbf", "\xf1\x80\x80\x80", "\xf3\xbf\xbf\xbf",
	"\xf4\x80\x80\x80", "\xf4\x8f\xbf\xbf", "\xc2\x80\xe1\x80\x80", "\xf1\x80\x80\x80\xc2\x80", "\xe1\x80\x80\xf1\x80\x80\x80",
	// invalid
	"\x80", "\xbf", "\xc2", "\xdf", "\xe1", "\xe1\x80", "\xf1", "\xf1\x80", "\xf1\x80\x80", // stray and missing continuation
	"\xc2\x80\x80", "\xe1\x80\x80\x80", "\xf1\x80\x80\x80\x80", // too many
	"\xc0\x80", "\xc1\xbf", "\xe0\x80\x80", "\xe0\x9f\xbf", "\xf0\x80\x80\x80", "\xf0\x8f\xbf\xbf", // overlong
	"\xed\xa0\x80", "\xed\xbf\xbf", "\xf4\x90\x80\x80", "\xf4\xbf\xbf\xbf", "\xf5\x80\x80\x80", "\xf8\x88\x80\x80\x80", // no character
	"\xfe\x80\x80\x80", "\xff\xbf\xbf\xbf", "\xfc\x90\x80\x80", "\xc2\xc2\x80", "\xe1\x80\xc2\x80", "\xf1\x80\x80\xe1\x80\x80", "\xe1\xe1\x80\x80",
	"\xc2a", "\xe1a\x80", "\xe1\x80a", "\xf1a\x80\x80", "\xf1\x80a\x80", "\xf1\x80\x80a", "\xf1\xc2\x80\x80", "\xf1\x80\x80\x7f",
}

// portText fills x with valid UTF-8: k = 0 ASCII, 1 to 3 mostly characters of two
// to four bytes, 4 a mixture with longer pieces of ASCII. The end is ASCII.
func portText(x []byte, k int, rng *rand.Rand) {
	for i := 0; i < len(x); {
		r := rune(rng.IntN(0x80))
		n := k
		if k == 4 {
			n = rng.IntN(4)
		}
		switch {
		case n == 1:
			r = 0x80 + rng.Int32N(0x780)
		case n == 2:
			if r = 0x800 + rng.Int32N(0xf800); 0xd800 <= r && r <= 0xdfff {
				r = 0xffff
			}
		case n == 3:
			r = 0x10000 + rng.Int32N(0x100000)
		case k == 4 && rng.IntN(4) == 0:
			for end := min(len(x), i+rng.IntN(100)); i < end; i++ {
				x[i] = byte(rng.IntN(0x80))
			}
			continue
		}
		if i+utf8.RuneLen(r) > len(x) {
			r = 'x'
		}
		i += utf8.EncodeRune(x[i:], r)
	}
}

func portCheck(t *testing.T, rec *golden.Recorder, im golden.Impl[portFn], group string, x []byte) byte {
	t.Helper()
	want := refValidate(x)
	c := rec.Case(im.Name, group, x)
	got := im.Fn(x)
	if got != want {
		t.Fatalf("%s %s: got %d want %d for %x", im.Name, group, got, want, x)
	}
	c.Out(got)
	return got
}

// TestPort uses valid text, the same text with one changed byte, and random bytes.
func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		portCheck(t, rec, im, "n0", []byte{})
		for _, n := range golden.Lens(300, 383, 384, 385, 512, 1000)[32:] {
			for k := 0; k < 6; k++ {
				x := golden.Place[byte](k+n, n)
				if k == 5 {
					golden.Fill(rng, x)
				} else {
					portText(x, k, rng)
				}
				group := fmt.Sprint("n", n)
				if got := portCheck(t, rec, im, group, x); k == 0 && got != 3 {
					t.Fatal("ASCII expected")
				}
				i := rng.IntN(n)
				old := x[i]
				x[i] = byte(rng.Uint32())
				portCheck(t, rec, im, group, x)
				x[i] = old
				x[n-1-rng.IntN(4)] |= 0x80 // near the end
				portCheck(t, rec, im, group, x)
			}
		}
	})
}

// TestPortPieces moves every kind of valid and invalid piece over all offsets,
// in ASCII and between other characters.
func TestPortPieces(t *testing.T) {
	rec := golden.Open(t, "pieces")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		around := []string{"x", "é", "漢", "😀"}
		for i, s := range portPieces {
			seen := byte(0)
			for at := 0; at < 132; at++ {
				fill := around[(i+at)%4]
				text := strings.Repeat("x", at%len(fill)) + strings.Repeat(fill, at/len(fill)) + s
				rest := []int{0, 1, 2, 3, 17, 40, 130}[(i+at*3)%7]
				if len(text)+rest < 32 {
					rest = 40
				}
				text += strings.Repeat("x", rest%len(fill)) + strings.Repeat(fill, rest/len(fill))
				x := golden.Place[byte](at, len(text))
				copy(x, text)
				seen |= 1 << portCheck(t, rec, im, fmt.Sprint("s", i), x)
			}
			if want := byte(1) << refValidate([]byte(s)); i > 1 && seen != want {
				t.Fatalf("%x: results %b, want %b", s, seen, want)
			}
		}
	})
}

// TestPortOpen cuts a character off at the end of a block of 16 or 64 bytes. Only ASCII
// follows, so that a loop with a shortcut for ASCII must look at the block before.
func TestPortOpen(t *testing.T) {
	rec := golden.Open(t, "open")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		for _, n := range []int{64, 80, 128, 191, 192, 200, 256, 300, 449} {
			for end := 16; end <= n; end += 16 {
				for i, s := range []string{"\xc2", "\xe1", "\xe1\x80", "\xf1", "\xf1\x80", "\xf1\x80\x80", "\xc2\x80", "\xf1\x80\x80\x80"} {
					x := golden.Place[byte](i, n)
					for j := range x {
						x[j] = 'x'
					}
					copy(x[end-len(s):], s)
					portCheck(t, rec, im, fmt.Sprint("n", n), x)
				}
			}
		}
	})
}

// portPair returns text with the bytes a and b, followed by the continuation bytes
// that a needs after b.
func portPair(a, b int) []byte {
	x := golden.Place[byte](b, 40+(a+b)%60)
	for i := range x {
		x[i] = 'x'
	}
	at := (a*3 + b) % (len(x) - 3)
	if a >= 0xf0 {
		x[at+2], x[at+3] = 0x80, 0xbf
	} else if a >= 0xe0 {
		x[at+2] = 0xbf
	}
	x[at], x[at+1] = byte(a), byte(b)
	return x
}

// TestPortPairs combines every first byte with the limits of the second one.
func TestPortPairs(t *testing.T) {
	rec := golden.Open(t, "pairs")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		for a := 0; a < 256; a++ {
			for _, b := range []int{0, 0x7f, 0x80, 0x8f, 0x90, 0x9f, 0xa0, 0xaf, 0xb0, 0xbf, 0xc0, 0xd5, 0xe1, 0xff} {
				portCheck(t, rec, im, fmt.Sprint("a", a/4), portPair(a, b))
			}
		}
	})
}

// TestPortAllPairs combines all pairs of bytes.
func TestPortAllPairs(t *testing.T) {
	if testing.Short() {
		t.Skip("slow")
	}
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		for i := 0; i < 1<<16; i++ {
			x := portPair(i>>8, i&0xff)
			if got, want := im.Fn(x), refValidate(x); got != want {
				t.Fatalf("%s: got %d want %d for %x", im.Name, got, want, x)
			}
		}
	})
}

var portSink int

func BenchmarkPort(b *testing.B) {
	texts := []struct{ name, text string }{
		{"ascii", "The quick brown fox jumps over the lazy dog. "},
		{"latin", "Zwölf Boxkämpfer jagen Viktor quer über den großen Sylter Deich, voilà! "},
		{"chinese", "天地玄黄，宇宙洪荒。日月盈昃，辰宿列张。"},
	}
	for _, text := range texts {
		for _, n := range []int{32, 100, 1000, 65536} {
			s := strings.Repeat(text.text, n/len(text.text)+1)[:n]
			for !utf8.ValidString(s) {
				s = s[:len(s)-1]
			}
			x := []byte(s)
			label := fmt.Sprintf("%s/n=%d", text.name, n)
			golden.Bench(b, impls, label, n, func(fn portFn, N int) {
				for i := 0; i < N; i++ {
					portSink += int(fn(x))
				}
			})
			golden.Ref(b, "go", label, n, func(N int) { // the standard library, also written in Go
				for i := 0; i < N; i++ {
					if utf8.Valid(x) {
						portSink++
					}
				}
			})
		}
	}
}
