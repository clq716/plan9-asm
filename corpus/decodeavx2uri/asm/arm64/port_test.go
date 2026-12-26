//go:build arm64 || plan9_record

// Origin: portLUT from segmentio/asm, base64/base64_amd64.go (MIT-0).

package base64

import (
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"strings"
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func(dst []byte, src []byte, lut *int8) (int, int)

const portLetters = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789"

// The URL alphabet. '/' is accepted for 63 as well, like in the original.
var portAlphabets = []string{portLetters + "-_"}

// portLUT builds the table like enableDecodeAVX2 upstream: the distance from the
// character to its value by high nibble, then flags by low nibble.
func portLUT(k int, alphabet string) *int8 {
	c62, c63 := int8(alphabet[62]), int8(alphabet[63])
	if c63 == '_' {
		c63 = '/'
	}
	lut := golden.New[[48]int8](k)
	*lut = [48]int8{
		0, 63 - c63, 62 - c62, 4, -65, -65, -71, -71,
		0, 0, 0, 0, 0, 0, 0, 0,
		0x15, 0x11, 0x11, 0x11, 0x11, 0x11, 0x11, 0x11,
		0x11, 0x11, 0x13, 0x1b, 0x1b, 0x1b, 0x1b, 0x1b,
	}
	lut[c62&15+16] = 0x1a
	lut[c63&15+16] = 0x1a
	return &lut[0]
}

// refValue is the value of a character, or -1.
func refValue(alphabet string, ch byte) int {
	if ch == '/' { // the original maps '_' to '/' first
		return 63
	}
	return strings.IndexByte(alphabet, ch)
}

// refDecode decodes blocks of 32 characters while 45 remain, up to the first
// block with a foreign character.
func refDecode(alphabet string, src []byte) (out []byte, consumed int) {
	for ; len(src) >= 45; src = src[32:] {
		var block []byte
		for i := 0; i < 32; i += 4 {
			word := 0
			for _, ch := range src[i : i+4] {
				v := refValue(alphabet, ch)
				if v < 0 {
					return out, consumed
				}
				word = word<<6 | v
			}
			block = append(block, byte(word>>16), byte(word>>8), byte(word))
		}
		out = append(out, block...)
		consumed += 32
	}
	return out, consumed
}

func portCheck(t *testing.T, rec *golden.Recorder, im golden.Impl[portFn], group string, k int, src []byte) {
	t.Helper()
	alphabet := portAlphabets[k/2%len(portAlphabets)]
	want, consumed := refDecode(alphabet, src)
	lut := portLUT(k/2, alphabet)
	// Room for the blocks before the one that is rejected, nothing else.
	dst := golden.Place[byte](k, len(want))
	var c *golden.Case
	if rec != nil {
		c = rec.Case(im.Name, group, src, lut)
	}
	w, r := im.Fn(dst, src, lut)
	if w != len(want) || r != consumed {
		t.Fatalf("%s %s len=%d k=%d: got %d, %d want %d, %d", im.Name, group, len(src), k, w, r, len(want), consumed)
	}
	if d := golden.Diff(dst, want); d != "" {
		t.Fatalf("%s %s len=%d k=%d: %s", im.Name, group, len(src), k, d)
	}
	if c != nil {
		c.Out(w, r, dst)
	}
}

// portInPlace is the function under test itself; impls may hold a wrapper around it.
var portInPlace portFn

// TestPortInPlace decodes to the start of the source, which works on amd64 because the
// result is shorter than the text. The characters that are not consumed must survive: the
// caller passes them to another decoder.
func TestPortInPlace(t *testing.T) {
	rec := golden.Open(t, "inplace")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(3)
		for k := 0; k < 300; k++ {
			n := []int{45 + rng.IntN(100), 45 + rng.IntN(500), 300 + rng.IntN(1000)}[k%3]
			src := portText(k, golden.Place[byte](k, n), func() int { return rng.IntN(64) })
			if k%4 == 3 {
				src[rng.IntN(n)] = '='
			}
			alphabet := portAlphabets[k/2%len(portAlphabets)]
			out, consumed := refDecode(alphabet, src)
			rest := append([]byte(nil), src[consumed:]...)
			lut := portLUT(k/2, alphabet)
			c := rec.Case(im.Name, fmt.Sprint("k", k/20), src, lut)
			w, r := portInPlace(src, src, lut)
			if w != len(out) || r != consumed {
				t.Fatalf("%s len=%d k=%d: got %d, %d want %d, %d", im.Name, n, k, w, r, len(out), consumed)
			}
			if d := golden.Diff(src[:w], out); d != "" {
				t.Fatalf("%s len=%d k=%d: %s", im.Name, n, k, d)
			}
			if d := golden.Diff(src[r:], rest); d != "" {
				t.Fatalf("%s len=%d k=%d: characters behind the consumed ones: %s", im.Name, n, k, d)
			}
			c.Out(w, r, src[:w], src[r:])
		}
	})
}

// portText fills src with characters of the alphabet that portCheck uses for k.
func portText(k int, src []byte, value func() int) []byte {
	alphabet := portAlphabets[k/2%len(portAlphabets)]
	for i := range src {
		src[i] = alphabet[value()&63]
	}
	return src
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		random := func() int { return rng.IntN(64) }
		for n := 45; n < 480; n++ {
			k := n + rng.IntN(4)
			portCheck(t, rec, im, fmt.Sprint("n", n), k, portText(k, golden.Place[byte](k, n), random))
			src := portText(k, golden.Place[byte](k, n), random)
			src[rng.IntN(n)] = byte(rng.Uint32()) // most often a foreign character
			portCheck(t, rec, im, fmt.Sprint("n", n), k, src)
		}
		for k := 0; k < 8; k++ {
			n := 1000 + rng.IntN(1000)
			portCheck(t, rec, im, "long", k, portText(k, golden.Place[byte](k, n), random))
		}
		// Every byte value, in the last block that is looked at and in earlier ones.
		for v := 0; v < 256; v++ {
			for k, n := range []int{45, 77, 141, 330, 461, 461} {
				k = 2*v + k
				src := portText(k, golden.Place[byte](k, n), random)
				src[rng.IntN((n-13)/32*32)] = byte(v)
				portCheck(t, rec, im, fmt.Sprint("byte", v/16), k, src)
			}
		}
		// A foreign character at every position.
		for _, n := range []int{45, 141, 461} {
			for pos := 0; pos < n; pos++ {
				src := portText(pos, golden.Place[byte](pos, n), random)
				src[pos] = "=\n .\x80\xff"[rng.IntN(6)]
				portCheck(t, rec, im, "position", pos, src)
			}
		}
		// Every value at every position.
		for v := 0; v < 64; v++ {
			for k, n := range []int{45, 461} {
				i := v
				k = 2*v + k
				src := portText(k, golden.Place[byte](k, n), func() int { i++; return i })
				portCheck(t, rec, im, "values", k, src)
			}
		}
	})
}

// portGo decodes eight characters at a time with a table of all characters.
func portGo(dst, src []byte, table *[256]uint8) (int, int) {
	w, r := 0, 0
	for ; len(src)-r >= 8 && len(dst)-w >= 8; r, w = r+8, w+6 {
		s := src[r : r+8 : r+8]
		a, b, c, d := table[s[0]], table[s[1]], table[s[2]], table[s[3]]
		e, f, g, h := table[s[4]], table[s[5]], table[s[6]], table[s[7]]
		if a|b|c|d|e|f|g|h >= 64 {
			break
		}
		binary.BigEndian.PutUint64(dst[w:], uint64(a)<<58|uint64(b)<<52|uint64(c)<<46|uint64(d)<<40|
			uint64(e)<<34|uint64(f)<<28|uint64(g)<<22|uint64(h)<<16)
	}
	return w, r
}

func BenchmarkPort(b *testing.B) {
	enc := base64.NewEncoding(portAlphabets[0]).WithPadding(base64.NoPadding)
	var table [256]uint8
	for ch := range table {
		table[ch] = uint8(refValue(portAlphabets[0], byte(ch))) // -1 is 255
	}
	for _, n := range []int{45, 77, 141, 269, 1024, 65536} {
		i := 0
		src := portText(0, make([]byte, n), func() int { i++; return i * 7 })
		dst, lut := make([]byte, n), portLUT(0, portAlphabets[0])
		part := src[:(n-13)/32*32]
		label := fmt.Sprint("n=", n)
		golden.Bench(b, impls, label, len(part), func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				fn(dst, src, lut)
			}
		})
		golden.Ref(b, "go", label, len(part), func(N int) {
			for i := 0; i < N; i++ {
				if w, _ := portGo(dst, part, &table); w != len(part)/4*3 {
					b.Fatal(w)
				}
			}
		})
		golden.Ref(b, "std", label, len(part), func(N int) {
			for i := 0; i < N; i++ {
				enc.Decode(dst, part)
			}
		})
	}
}
