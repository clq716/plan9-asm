//go:build arm64 || plan9_record

package jsonstring

import (
	"encoding/binary"
	"fmt"
	"math/rand/v2"
	"strings"
	"testing"
	"unicode/utf8"
	"unsafe"

	"plan9asm/internal/golden"
)

type portFn = func(dst, src unsafe.Pointer, n int, tables *nibbleTables, seqs *[256]uint64, utf8 *utf8Tables) (consumed, written int)

// newNibbleTables returns the tables for the bytes in need, or false if they need
// more than eight distinct sets of low nibbles.
func newNibbleTables(need *[256]bool) (t nibbleTables, ok bool) {
	bits, next := map[uint16]byte{}, 1
	for hi := 0; hi < 16; hi++ {
		var set uint16
		for lo := 0; lo < 16; lo++ {
			if need[hi<<4|lo] {
				set |= 1 << lo
			}
		}
		if set != 0 && bits[set] == 0 {
			bits[set] = byte(next)
			for lo := 0; lo < 16; lo++ {
				if set>>lo&1 != 0 {
					t.Lo[lo] |= byte(next)
				}
			}
			next <<= 1
		}
		t.Hi[hi] = bits[set]
	}
	return t, next <= 256
}

func portSeq(text string) (seq uint64) {
	for i := range text {
		seq |= uint64(text[i]) << (8 * i)
	}
	return seq | uint64(len(text))<<56
}

type portConfig struct {
	need   [256]bool
	tables nibbleTables
	seqs   [256]uint64
	hits   []byte // the bytes with a sequence
}

// newConfig returns the tables of the JSON encoder, with or without the
// characters of HTML.
func newConfig(html bool) *portConfig {
	c := new(portConfig)
	for b := range 0x80 {
		short := strings.IndexByte("\"\\\b\f\n\r\t", byte(b))
		switch {
		case short >= 0:
			c.seqs[b] = portSeq("\\" + "\"\\bfnrt"[short:short+1])
		case b < 0x20 || html && strings.IndexByte("<>&", byte(b)) >= 0:
			c.seqs[b] = portSeq(fmt.Sprintf("\\u%04x", b))
		default:
			continue
		}
		c.need[b] = true
		c.hits = append(c.hits, byte(b))
	}
	c.tables, _ = newNibbleTables(&c.need)
	return c
}

// refReplace follows the contract byte by byte up to the given position.
func refReplace(src []byte, stop int, cfg *portConfig) (dst []byte, consumed int) {
	for i, c := range src[:stop] {
		if !cfg.need[c] {
			dst = append(dst, c)
			continue
		}
		seq := cfg.seqs[c]
		if seq == 0 {
			return dst, i
		}
		for k := uint64(0); k < seq>>56; k++ {
			dst = append(dst, byte(seq>>(8*k)))
		}
		if i+1+32 > len(src) {
			return dst, i + 1
		}
	}
	return dst, stop
}

// refStop returns the place where the validation stops. The amd64 original finds
// a problem in the block of the first byte with which the text is no longer the
// beginning of a valid text; for c0, c1 and f5 to ff this is the byte after it.
func refStop(src []byte) int {
	n := len(src) &^ 31
	last := 0 // the start of the character before at
	for at := 0; at < n; {
		c, size, shown := src[at], 1, -1
		switch {
		case c >= 0xf0:
			size = 4
		case c >= 0xe0:
			size = 3
		case c >= 0xc0:
			size = 2
		case c >= 0x80:
			shown = at
		}
		for k := 1; k < size && shown < 0; k++ {
			if at+k == n {
				return at // cut
			}
			b := src[at+k]
			if b&0xc0 != 0x80 || k == 1 && (c < 0xc2 || c > 0xf4 || c == 0xe0 && b < 0xa0 || c == 0xed && b >= 0xa0 ||
				c == 0xf0 && b < 0x90 || c == 0xf4 && b >= 0x90) {
				shown = at + k
			}
		}
		if shown < 0 {
			if r, _ := utf8.DecodeRune(src[at:]); r == 0x2028 || r == 0x2029 {
				shown = at + 2
			}
		}
		if shown < 0 {
			last, at = at, at+size
			continue
		}
		block := shown &^ 31
		if at < block {
			return at
		}
		// a valid character goes from the previous block into this one
		for i := last; i >= 0 && i > block-4; i-- {
			if _, size := utf8.DecodeRune(src[i:]); i < block && src[i] >= 0xc0 && i+size > block {
				return i
			}
		}
		for i := block; ; i++ {
			if src[i] >= 0x80 {
				return i
			}
		}
	}
	return n
}

func portCheck(t *testing.T, rec *golden.Recorder, im golden.Impl[portFn], group string, k int, src []byte, cfg *portConfig) (consumed, stop int) {
	t.Helper()
	stop = refStop(src)
	want, wantN := refReplace(src, stop, cfg)
	dst := golden.Place[byte](k, 6*len(src)+32)
	var c *golden.Case
	if rec != nil {
		c = rec.Case(im.Name, group, src, &cfg.tables)
	}
	consumed, written := im.Fn(unsafe.Pointer(&dst[0]), unsafe.Pointer(unsafe.SliceData(src)), len(src), &cfg.tables, &cfg.seqs, &utf8ValidationTables)
	if consumed != wantN || written != len(want) {
		t.Fatalf("%s %s: got %d, %d want %d, %d for %x", im.Name, group, consumed, written, wantN, len(want), src)
	}
	if d := golden.Diff(dst[:written], want); d != "" {
		t.Fatalf("%s %s: %s for %x", im.Name, group, d, src)
	}
	if c != nil {
		c.Out(dst[:written], consumed, written)
	}
	return consumed, stop
}

var portInvalid = []string{
	"\u2028", "\u2029", "\x80", "\xbf", "\xc2", "\xdf", "\xe1", "\xe1\x80", "\xf1", "\xf1\x80", "\xf1\x80\x80",
	"\xc2\x80\x80", "\xe1\x80\x80\x80", "\xf1\x80\x80\x80\x80",
	"\xc0\x80", "\xc1\xbf", "\xe0\x80\x80", "\xe0\x9f\xbf", "\xf0\x80\x80\x80", "\xf0\x8f\xbf\xbf",
	"\xed\xa0\x80", "\xed\xbf\xbf", "\xf4\x90\x80\x80", "\xf4\xbf\xbf\xbf", "\xf5\x80\x80\x80", "\xf8\x88\x80\x80\x80",
	"\xfe\x80\x80\x80", "\xff\xbf\xbf\xbf", "\xc2\xc2\x80", "\xe1\x80\xc2\x80", "\xf1\x80\x80\xe1\x80\x80", "\xe1\xe1\x80\x80",
	"\xc2a", "\xe1a\x80", "\xe1\x80a", "\xf1a\x80\x80", "\xf1\x80a\x80", "\xf1\x80\x80a",
}

// near U+2028: they share two or all but one bit of the bytes
var portValid = []rune("\u2027\u202a\u2026\u202b\u2020\u2068\u20a8\u3028\u1028\u2128\u0080\u07ff\u0800\ud7ff\ue000\uffff\U00010000\U0010ffff\u201c\u201d\u20ac\u4e28\u00a8")

// portText returns n bytes of text: characters of the given kinds ('a' ASCII,
// 'e' to be replaced, 2, 3 and 4 by length, 'v' one of portValid, 'r' a run of
// ASCII), without a problem except that the end may be cut.
func portText(k, n int, kinds string, cfg *portConfig, rng *rand.Rand) []byte {
	var text []byte
	for len(text) < n {
		r := rune(0)
		switch kinds[rng.IntN(len(kinds))] {
		case 'a':
			r = 'a' + rng.Int32N(26)
		case 'e':
			r = rune(cfg.hits[rng.IntN(len(cfg.hits))])
		case '2':
			r = 0x80 + rng.Int32N(0x780)
		case '3':
			r = 0x800 + rng.Int32N(0xf800)
			if r == 0x2028 || r == 0x2029 || 0xd800 <= r && r < 0xe000 {
				r = 0x202a
			}
		case '4':
			r = 0x10000 + rng.Int32N(0x100000)
		case 'v':
			r = portValid[rng.IntN(len(portValid))]
		case 'r':
			text = append(text, strings.Repeat("run of ", 12)[:rng.IntN(80)]...)
			continue
		}
		text = utf8.AppendRune(text, r)
	}
	src := golden.Place[byte](k, n)
	copy(src, text)
	return src
}

var portKinds = []string{"a", "aaaaaaaae", "2", "3", "4", "v", "a2", "aaaaaaa3", "234", "a23ev", "rrr3e", "333333333333e", "aaaaaaaaaaaaaaaa2"}

// TestPort uses valid text of all lengths and mixtures, also with one changed byte.
func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		configs := []*portConfig{newConfig(true), newConfig(false)}
		for _, n := range golden.Lens(200, 255, 256, 257, 300, 1000) {
			for k := 0; k < 6; k++ {
				cfg := configs[k%2]
				src := portText(k, n, portKinds[(n+k*2)%len(portKinds)], cfg, rng)
				portCheck(t, rec, im, fmt.Sprint("n", n), k/2, src, cfg)
				if k%3 == 0 && n > 0 {
					src[rng.IntN(n)] = byte(rng.Uint32())
					portCheck(t, rec, im, fmt.Sprint("n", n), k/2, src, cfg)
				}
			}
		}
	})
}

// TestPortProblems puts every kind of invalid text, and U+2028 and U+2029, at
// all offsets of a block, with different characters and replacements around it.
func TestPortProblems(t *testing.T) {
	rec := golden.Open(t, "problems")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(2)
		cfg := newConfig(true)
		stops := 0
		for i, bad := range portInvalid {
			for at := 0; at < 70; at++ {
				n := []int{96, 128, 131, 200}[rng.IntN(4)]
				text := make([]byte, 0, 300)
				before := portText(at, at, portKinds[rng.IntN(len(portKinds))], cfg, rng)
				for len(before) > 0 && !utf8.Valid(before) { // do not cut the last character
					before = before[:len(before)-1]
				}
				text = append(append(text, strings.Repeat("x", at-len(before))...), before...)
				text = append(text, bad...)
				text = append(text, portText(at, 300-len(text), portKinds[rng.IntN(len(portKinds))], cfg, rng)...)
				src := golden.Place[byte](at, n)
				copy(src, text)
				if consumed, stop := portCheck(t, rec, im, fmt.Sprint("p", i), at/2, src, cfg); consumed == stop && stop < n&^31 {
					stops++
				}
			}
		}
		if stops < 1000 && !golden.Varied() {
			t.Fatal("too few stops: ", stops)
		}
	})
}

// TestPortSingle puts one separator, one invalid byte and one replacement at every
// position of text that is clean otherwise, so that each vector has to find it.
func TestPortSingle(t *testing.T) {
	rec := golden.Open(t, "single")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(5)
		cfg := newConfig(true)
		for _, n := range []int{64, 96, 160, 192} {
			for at := 0; at < n; at++ {
				for k, s := range []string{"\u2028", "\u2029", "\x80", "\u202a", "<", "\xff"} {
					src := golden.Place[byte](at, n)
					for i := range src {
						src[i] = 'x'
					}
					if at%2 == 1 { // wide text from the beginning
						for i := 0; i+1 < at; i += 2 {
							copy(src[i:], "é")
						}
					} else if at >= 32 && at%8 == 4 && k < 4 { // no other character in the block
						copy(src[rng.IntN(at/32)*32:], "é")
					}
					copy(src[at:], s)
					portCheck(t, rec, im, fmt.Sprint("n", n, "/", k), at/2, src, cfg)
				}
			}
		}
	})
}

// TestPortZeros uses tables that let control characters pass, so that whole vectors
// may be zero, behind text that is not ASCII and with one problem or replacement.
func TestPortZeros(t *testing.T) {
	rec := golden.Open(t, "zeros")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(6)
		cfg := &portConfig{hits: []byte("\"\\")}
		for _, b := range cfg.hits {
			cfg.need[b], cfg.seqs[b] = true, portSeq("\\"+string(rune(b)))
		}
		cfg.tables, _ = newNibbleTables(&cfg.need)
		for _, s := range []string{"\u2028", "\xff", "\xe1\x80", "\u202a", "\"", "\x80"} {
			for at := 32; at < 192; at++ {
				src := golden.Place[byte](at, 192+at%2*37)
				clear(src)
				copy(src, "é")
				if at%3 == 0 {
					copy(src[rng.IntN(at/16)*16:], "é")
				}
				copy(src[at:], s)
				portCheck(t, rec, im, fmt.Sprint("at", at/16), at/2, src, cfg)
			}
		}
	})
}

// TestPortSpan lets a valid character go over the end of a block, with a problem
// behind it: the function stops at the start of this character if the problem is
// in the same block as its end.
func TestPortSpan(t *testing.T) {
	rec := golden.Open(t, "span")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		cfg := newConfig(true)
		for i, bad := range []string{"x", "\u2028", "\xff", "\xe1\x80"} {
			for _, end := range []int{32, 64, 96, 128, 160} {
				for _, s := range []string{"é", "漢", "😀"} {
					for k := 1; k < len(s); k++ {
						for _, at := range []int{0, 3, 13, 24, 27, 32, 60, 70} {
							src := golden.Place[byte](k, end+32+(at+k)%3*32)
							for i := range src {
								src[i] = 'x'
							}
							if at%2 == 0 {
								copy(src, "é")
							}
							copy(src[end-k:], s)
							if p := end - k + len(s) + at; p < len(src) {
								copy(src[p:], bad)
							}
							portCheck(t, rec, im, fmt.Sprint("i", i, "/", end), at/3, src, cfg)
						}
					}
				}
			}
		}
	})
}

// TestPortStale makes two calls in a row. The first one leaves an open character
// behind in the registers, which the second one must not take for its own text.
func TestPortStale(t *testing.T) {
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		cfg := newConfig(true)
		first := []byte(strings.Repeat("x", 40) + "<" + strings.Repeat("x", 20) + "😀" + strings.Repeat("x", 31))
		for _, n := range []int{32, 64} {
			second := []byte("<" + strings.Repeat("x", n-1) + strings.Repeat("é", 48))
			want, _ := refReplace(second, len(second), cfg)
			dst := make([]byte, 6*200+32)
			d, a, b, tables, seqs, valid := unsafe.Pointer(&dst[0]), unsafe.Pointer(&first[0]), unsafe.Pointer(&second[0]), &cfg.tables, &cfg.seqs, &utf8ValidationTables
			na, nb := len(first), len(second)
			im.Fn(d, a, na, tables, seqs, valid)
			consumed, written := im.Fn(d, b, nb, tables, seqs, valid)
			if consumed != len(second) || string(dst[:written]) != string(want) {
				t.Fatalf("%s n=%d: got %d, %d want %d, %d", im.Name, n, consumed, written, len(second), len(want))
			}
		}
	})
}

// TestPortCut ends the text after every byte of every kind of character.
func TestPortCut(t *testing.T) {
	rec := golden.Open(t, "cut")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(3)
		cfg := newConfig(true)
		for k := 0; k < 700; k++ {
			end := 32 * (1 + k%5)
			text := append([]byte(nil), portText(k, end, []string{"a", "a", "3", "a234"}[k%4], cfg, rng)...)
			s := []string{"é", "漢", "😀", "\u2028", "\xc0", "\xf5\x80", "\ue000", "\xe2\x80\xaa", "\u201c"}[rng.IntN(9)]
			if k%4 < 2 {
				copy(text[end-1-rng.IntN(len(s)):], s)
			}
			text = append(text, "xxxxx xxxxx xxxxx xxxxx xxxxx xxxxx <"...)
			if k%8 >= 4 { // the character goes on in the next block
				for i := end - 4; i < end; i++ {
					if i+len(s) > end && string(text[i:end]) == s[:end-i] {
						copy(text[i:], s)
					}
				}
			}
			src := golden.Place[byte](k, end+[]int{0, 1, 31, 32, 37}[rng.IntN(5)])
			copy(src, text)
			portCheck(t, rec, im, fmt.Sprint("end", end, "/", len(s)), k/2, src, cfg)
		}
	})
}

// TestPortRandom compares many more texts with the reference.
func TestPortRandom(t *testing.T) {
	if testing.Short() {
		t.Skip("slow")
	}
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(4)
		cfg := newConfig(true)
		for k := 0; k < 30000; k++ {
			src := portText(k, rng.IntN(250), portKinds[rng.IntN(len(portKinds))], cfg, rng)
			for range rng.IntN(3) {
				if len(src) > 0 {
					copy(src[rng.IntN(len(src)):], portInvalid[rng.IntN(len(portInvalid))])
				}
			}
			portCheck(t, nil, im, "random", k/2, src, cfg)
		}
	})
}

// portGo is a plain Go version: a table for every byte, runs are copied at once.
func portGo(dst, src []byte, cfg *portConfig) int {
	start, w := 0, 0
	for i := 0; i < len(src); {
		c := src[i]
		if c >= 0x80 {
			r, size := utf8.DecodeRune(src[i:])
			if r == utf8.RuneError && size == 1 || r&^1 == 0x2028 {
				break
			}
			i += size
			continue
		}
		if !cfg.need[c] {
			i++
			continue
		}
		w += copy(dst[w:], src[start:i])
		seq := cfg.seqs[c]
		binary.LittleEndian.PutUint64(dst[w:], seq)
		w += int(seq >> 56)
		i++
		start = i
	}
	return w + copy(dst[w:], src[start:])
}

var portSink int

func BenchmarkPort(b *testing.B) {
	cfg := newConfig(true)
	texts := []struct{ name, text string }{
		{"clean", "The quick brown fox jumps over the lazy dog while everybody watches it from the garden"},
		{"sparse", "The quick brown fox jumps over the lazy dog, he said \"yes\" and left without any other words <br> again and again as always"},
		{"dense", "hello \"world\" <tag> & \x01 \"a\":\"b\", next"},
		{"latin", "Zwölf Boxkämpfer jagen Viktor quer über den großen Sylter Deich voilà déjà vu"},
		{"chinese", "天地玄黄， 宇宙洪荒。 日月盈昃， 辰宿列张。 寒来暑往， 秋收冬藏。"},
		{"quotes", "He said “yes” — and then “no” … the quick brown fox jumps over the lazy dog while everybody watches"},
	}
	for _, text := range texts {
		// many different places in a long text without a period
		rng := golden.NewRand(1)
		words := strings.Fields(text.text)
		var all []byte
		for len(all) < 1<<18 {
			all = append(append(all, words[rng.IntN(len(words))]...), ' ')
		}
		for _, n := range []int{40, 200, 4096} {
			var srcs [][]byte
			for at := 0; at+n+4 < len(all) && len(srcs) < 4096; at += max(n, 60) {
				for all[at]&0xc0 == 0x80 {
					at++
				}
				srcs = append(srcs, all[at:at+n])
			}
			dst := make([]byte, 6*n+32)
			label := fmt.Sprintf("%s/n=%d", text.name, n)
			golden.Bench(b, impls, label, n, func(fn portFn, N int) {
				for i := 0; i < N; i++ {
					src := srcs[i%len(srcs)]
					_, w := fn(unsafe.Pointer(&dst[0]), unsafe.Pointer(&src[0]), n, &cfg.tables, &cfg.seqs, &utf8ValidationTables)
					portSink += w
				}
			})
			golden.Ref(b, "go", label, n, func(N int) {
				for i := 0; i < N; i++ {
					portSink += portGo(dst, srcs[i%len(srcs)], cfg)
				}
			})
		}
	}
}
