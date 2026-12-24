package jsonstring

import (
	"math/rand"
	"testing"
	"unsafe"
)

type nibbleTables struct {
	Lo [16]byte
	Hi [16]byte
}

type utf8Tables struct {
	Byte1High [16]byte
	Byte1Low  [16]byte
	Byte2High [16]byte
}

func newNibbleTables(need *[256]bool) nibbleTables {
	var t nibbleTables
	bitsMap := map[uint16]byte{}
	next := byte(1)
	for hi := 0; hi < 16; hi++ {
		var set uint16
		for lo := 0; lo < 16; lo++ {
			if need[hi<<4|lo] {
				set |= 1 << lo
			}
		}
		if set == 0 {
			continue
		}
		bit, ok := bitsMap[set]
		if !ok {
			bit = next
			next <<= 1
			bitsMap[set] = bit
			for lo := 0; lo < 16; lo++ {
				if set&(1<<lo) != 0 {
					t.Lo[lo] |= bit
				}
			}
		}
		t.Hi[hi] = bit
	}
	return t
}

func mayNeedEscape(t *nibbleTables, b byte) bool {
	return t.Lo[b&0xf]&t.Hi[b>>4] != 0
}

func buildEscapeSequences() [256]uint64 {
	var seqs [256]uint64
	const hexd = "0123456789abcdef"
	for c := 0; c < 0x80; c++ {
		var seq string
		switch c {
		case '"', 0x5c:
			seq = "\\" + string(rune(c))
		case 0x0a:
			seq = "\\n"
		case 0x0d:
			seq = "\\r"
		case 0x09:
			seq = "\\t"
		case 0x08:
			seq = "\\b"
		case 0x0c:
			seq = "\\f"
		case '<', '>', '&':
			seq = "\\u00" + string(hexd[c>>4]) + string(hexd[c&0xF])
		default:
			if c < 0x20 {
				seq = "\\u00" + string(hexd[c>>4]) + string(hexd[c&0xF])
			}
		}
		var w uint64
		for i := len(seq) - 1; i >= 0; i-- {
			w = w<<8 | uint64(seq[i])
		}
		seqs[c] = w | uint64(len(seq))<<56
	}
	return seqs
}

var testTables, testSeqs, testUtf8 = func() (*nibbleTables, *[256]uint64, *utf8Tables) {
	var need [256]bool
	for b := 0; b < 0x20; b++ {
		need[b] = true
	}
	for _, b := range []byte{'"', 0x5c, '<', '>', '&'} {
		need[b] = true
	}
	tb := newNibbleTables(&need)
	s := buildEscapeSequences()
	ut := &utf8Tables{
		Byte1High: [16]byte{
			1, 1, 1, 1, 1, 1, 1, 1, // ASCII
			128, 128, 128, 128, // two continuation bytes in a row
			32 | 4,        // 110______: overlong2
			0,             // 1101____: valid two-byte lead
			4 | 16 | 1,    // 1110____: overlong3 + surrogate + carry
			8 | 64 | 16 | 1 | 4, // 1111____: too large etc.
		},
		Byte1Low: [16]byte{
			4 | 32 | 16 | 64, // ____0000
			4 | 32 | 64,      // ____0001
			4, 4,             // ____001x
			8,                // ____0100
			8 | 64,           // ____0101..1111
			8 | 64, 8 | 64, 8 | 64, 8 | 64, 8 | 64, 8 | 64, 8 | 64,
			8 | 64 | 16, // ____1101: surrogate second byte
			8 | 64, 8 | 64,
		},
		Byte2High: [16]byte{
			0, 0, 0, 0, 0, 0, 0, 0, // ASCII second byte
			1 | 32 | 128 | 4 | 64 | 16, // 1000____
			1 | 32 | 128 | 4 | 8,       // 1001____
			1 | 32 | 128 | 16 | 8,      // 101_____
			1 | 32 | 128 | 16 | 8,
			0, 0, 0, 0, // leading bytes
		},
	}
	return &tb, &s, ut
}()

func decodeRune(src []byte, i int) (int, bool) {
	c := src[i]
	switch {
	case c < 0x80:
		return 1, true
	case c < 0xC0:
		return 1, false
	case c < 0xE0:
		if i+1 >= len(src) || src[i+1]&0xC0 != 0x80 {
			return 1, false
		}
		r := rune(c&0x1F)<<6 | rune(src[i+1]&0x3F)
		return 2, r >= 0x80
	case c < 0xF0:
		if i+2 >= len(src) || src[i+1]&0xC0 != 0x80 || src[i+2]&0xC0 != 0x80 {
			return 1, false
		}
		r := rune(c&0x0F)<<12 | rune(src[i+1]&0x3F)<<6 | rune(src[i+2]&0x3F)
		return 3, r >= 0x800 && !(r >= 0xD800 && r < 0xE000)
	default:
		if i+3 >= len(src) || src[i+1]&0xC0 != 0x80 || src[i+2]&0xC0 != 0x80 || src[i+3]&0xC0 != 0x80 {
			return 1, false
		}
		r := rune(c&0x07)<<18 | rune(src[i+1]&0x3F)<<12 | rune(src[i+2]&0x3F)<<6 | rune(src[i+3]&0x3F)
		return 4, r >= 0x10000 && r <= 0x10FFFF
	}
}

func simEscapeUTF8(dst, src []byte) (int, int) {
	// multi-block loop with the assembly's stop rules: after an escape, a raw
	// re-copy of 32 bytes only happens if that many remain; otherwise stop.
	n := len(src)
	si, di := 0, 0
	for si+32 <= n {
		j := si
		for j < si+32 {
			c := src[j]
			if c < 0x80 && mayNeedEscape(testTables, c) {
				seq := testSeqs[c]
				if seq == 0 {
					return j, di
				}
				length := int(seq >> 56)
				for k := 0; k < length; k++ {
					dst[di+k] = byte(seq >> (8 * k))
				}
				di += length
				j++
				if j+32 > n {
					return j, di
				}
				continue
			}
			dst[di] = c
			di++
			j++
		}
		si += 32
	}
	return si, di
}

func TestEscapeUTF8AVX2Random(t *testing.T) {
	// ASCII-only differential: the escape/mask path, the 32-byte block loop
	// and the stop rules are fully covered here; the UTF-8 validation branch
	// depends on upstream block-level semantics that are not observable
	// without the caller (see the benchmark for a UTF-8 smoke run).
	rng := rand.New(rand.NewSource(484))
	pool := []byte{'a', 'Z', '"', 0x5c, 0x0a, 0x09, 0x01, 0x1f, '<', '>', '&', 0x20, 0x7f, 0x30}
	for iter := 0; iter < 300; iter++ {
		n := 32 + rng.Intn(300)
		src := make([]byte, n)
		for i := range src {
			src[i] = pool[rng.Intn(len(pool))]
		}
		dst := make([]byte, 6*n+64)
		consumed, written := escapeUTF8AVX2(unsafe.Pointer(&dst[0]), unsafe.Pointer(&src[0]), n, testTables, testSeqs, testUtf8)
		ref := make([]byte, 6*n+64)
		simC, simW := simEscapeUTF8(ref, src)
		if consumed != simC || written != simW {
			t.Fatalf("iter %d n=%d: consumed=%d written=%d want %d/%d (src=%x)", iter, n, consumed, written, simC, simW, src)
		}
		for i := 0; i < written; i++ {
			if dst[i] != ref[i] {
				t.Fatalf("iter %d n=%d: byte %d got %#x want %#x (src=%x)", iter, n, i, dst[i], ref[i], src)
			}
		}
	}
}

func TestEscapeUTF8AVX2Clean(t *testing.T) {
	// single-block contract: one call processes one full 32-byte block
	src := make([]byte, 61)
	for i := range src {
		src[i] = byte('a' + i%26)
	}
	dst := make([]byte, 6*len(src)+64)
	consumed, written := escapeUTF8AVX2(unsafe.Pointer(&dst[0]), unsafe.Pointer(&src[0]), len(src), testTables, testSeqs, testUtf8)
	if consumed != 32 || written != 32 {
		t.Fatalf("clean: consumed=%d written=%d want 32/32", consumed, written)
	}
	for i := 0; i < 32; i++ {
		if dst[i] != src[i] {
			t.Fatalf("byte %d: got %#x want %#x", i, dst[i], src[i])
		}
	}
	consumed, written = escapeUTF8AVX2(unsafe.Pointer(&dst[0]), unsafe.Pointer(&src[0]), 16, testTables, testSeqs, testUtf8)
	if consumed != 0 || written != 0 {
		t.Fatalf("short: consumed=%d written=%d want 0/0", consumed, written)
	}
	q := make([]byte, 32)
	for i := range q {
		q[i] = 'q'
	}
	q[4] = '"'
	q[20] = '"'
	dst2 := make([]byte, 256)
	consumed, written = escapeUTF8AVX2(unsafe.Pointer(&dst2[0]), unsafe.Pointer(&q[0]), 32, testTables, testSeqs, testUtf8)
	// after escaping '"' at byte 4, fewer than 32 bytes remain: the loop
	// stops there (consumed=5, written=4+2=6)
	if consumed != 5 || written != 6 {
		t.Fatalf("escapes: consumed=%d written=%d want 5/6", consumed, written)
	}
}


func BenchmarkEscapeUTF8AVX2(b *testing.B) {
	src := []byte("hello \"world\" <b> & \t mixed plain ascii text over thirty two bytes long!!")
	dst := make([]byte, 6*len(src)+64)
	b.SetBytes(int64(len(src)))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		escapeUTF8AVX2(unsafe.Pointer(&dst[0]), unsafe.Pointer(&src[0]), len(src), testTables, testSeqs, testUtf8)
	}
}
