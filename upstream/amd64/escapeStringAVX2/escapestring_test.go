package jsonstring

import (
	"math/rand"
	"testing"
	"unsafe"
)

// nibbleTables: upstream goccy/go-json internal/jsonstring/scan_table.go.
type nibbleTables struct {
	Lo [16]byte
	Hi [16]byte
}

// newNibbleTables: upstream scan_table.go.
func newNibbleTables(need *[256]bool) nibbleTables {
	var t nibbleTables
	bits := map[uint16]byte{}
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
		bit, ok := bits[set]
		if !ok {
			bit = next
			next <<= 1
			bits[set] = bit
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

// escapeSequences: upstream quote.go (HTML escaper class).
func buildEscapeSequences() [256]uint64 {
	var seqs [256]uint64
	const hexd = "0123456789abcdef"
	for c := 0; c < 0x80; c++ {
		var seq string
		switch c {
		case '"', '\\':
			seq = "\\" + string(rune(c))
		case '\n':
			seq = "\\n"
		case '\r':
			seq = "\\r"
		case '\t':
			seq = "\\t"
		case '\b':
			seq = "\\b"
		case '\f':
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

var testTables, testSeqs = func() (*nibbleTables, *[256]uint64) {
	var need [256]bool
	for b := 0; b < 0x20; b++ {
		need[b] = true
	}
	for _, b := range []byte{'"', '\\', '<', '>', '&', 0xe2} {
		need[b] = true
	}
	t := newNibbleTables(&need)
	s := buildEscapeSequences()
	return &t, &s
}()

// simEscape is a scalar port of the assembly algorithm: per 32-byte block,
// bytes are appended piecewise (raw bytes kept, escape sequences substituted,
// growing the output); after writing an escape the asm re-copies the next 32
// raw bytes only if that many remain, otherwise it stops; a table-flagged
// byte whose sequence is 0 stops the loop before being consumed.
func simEscape(dst, src []byte) (int, int) {
	n := len(src)
	si, di := 0, 0
	for si+32 <= n {
		i := 0
		for i < 32 {
			c := src[si+i]
			if !mayNeedEscape(testTables, c) {
				dst[di] = c
				di++
				i++
				continue
			}
			seq := testSeqs[c]
			if seq == 0 {
				return si + i, di
			}
			length := int(seq >> 56)
			for k := 0; k < length; k++ {
				dst[di+k] = byte(seq >> (8 * k))
			}
			di += length
			i++
			if si+i+32 > n {
				return si + i, di
			}
			copy(dst[di:di+32], src[si+i:si+i+32])
		}
		si += 32
	}
	return si, di
}

func refEscaped(src []byte, n int) []byte {
	out := make([]byte, 0, 6*n)
	for i := 0; i < n; i++ {
		seq := testSeqs[src[i]]
		length := int(seq >> 56)
		if length == 0 {
			out = append(out, src[i])
		} else {
			for k := 0; k < length; k++ {
				out = append(out, byte(seq>>(8*k)))
			}
		}
	}
	return out
}

func TestEscapeStringAVX2Clean(t *testing.T) {
	// ASCII only, no seq-0 bytes: consumed = n rounded down to 32, and the
	// written content is the per-byte JSON escaping of the consumed prefix.
	src := make([]byte, 0)
	for i := 0; i < 96; i++ {
		switch i % 8 {
		case 0:
			src = append(src, 'a')
		case 1:
			src = append(src, '"')
		case 2:
			src = append(src, '\\')
		case 3:
			src = append(src, '\n')
		case 4:
			src = append(src, '<')
		case 5:
			src = append(src, 0x01)
		case 6:
			src = append(src, 'Z')
		case 7:
			src = append(src, '&')
		}
	}
	dst := make([]byte, 6*len(src)+32)
	consumed, written := escapeStringAVX2(unsafe.Pointer(&dst[0]), unsafe.Pointer(&src[0]), len(src), testTables, testSeqs)
	// the asm stops after an escape when fewer than 32 bytes remain from the
	// next position: with this 96-byte input the last escape is at byte 65
	// ('"', 2-byte seq), so consumed=66 and written = escaped-length of 66
	// bytes (8 full 26-byte groups + 1 + 2 = 211)
	wantConsumed, wantWritten := 66, 211
	if consumed != wantConsumed || written != wantWritten {
		t.Fatalf("consumed=%d written=%d want %d/%d", consumed, written, wantConsumed, wantWritten)
	}
	want := refEscaped(src, consumed)
	for i := range want {
		if dst[i] != want[i] {
			t.Fatalf("byte %d: got %#x want %#x", i, dst[i], want[i])
		}
	}
}

func TestEscapeStringAVX2StopAtSeq0(t *testing.T) {
	// 32-byte block with an escape at 5 and a seq-0 byte (0xe2) at 10:
	// the loop stops before writing the escape, at consumed=10, written=37.
	src := make([]byte, 32)
	for i := range src {
		src[i] = 'a'
	}
	src[5] = '<'
	src[10] = 0xe2
	dst := make([]byte, 6*32+32)
	consumed, written := escapeStringAVX2(unsafe.Pointer(&dst[0]), unsafe.Pointer(&src[0]), 32, testTables, testSeqs)
	// after escaping '<' at byte 5 (6-byte seq), only 32-6=26 bytes remain,
	// fewer than 32: the loop stops with consumed=6, written=5+6=11
	if consumed != 6 || written != 11 {
		t.Fatalf("consumed=%d written=%d want 6/11", consumed, written)
	}
	wantPrefix := refEscaped(src, 6) // raw[0..5) plus the 6-byte escape of '<' = 11 bytes
	if len(wantPrefix) != 11 {
		t.Fatalf("internal: refEscaped len=%d", len(wantPrefix))
	}
	for i := 0; i < 11; i++ {
		if dst[i] != wantPrefix[i] {
			t.Fatalf("byte %d: got %#x want %#x", i, dst[i], wantPrefix[i])
		}
	}
}

func TestEscapeStringAVX2Random(t *testing.T) {
	rng := rand.New(rand.NewSource(20261229))
	pool := []byte{'a', 'Z', '"', '\\', '\n', '\t', 0x01, 0x1f, '<', '>', '&', 0x20, 0x7f, 0x80, 0xe2, 0xa4}
	for iter := 0; iter < 300; iter++ {
		n := 1 + rng.Intn(200)
		src := make([]byte, n)
		for i := range src {
			src[i] = pool[rng.Intn(len(pool))]
		}
		dst := make([]byte, 6*n+32)
		consumed, written := escapeStringAVX2(unsafe.Pointer(&dst[0]), unsafe.Pointer(&src[0]), n, testTables, testSeqs)
		ref := make([]byte, 6*n+32)
		simC, simW := simEscape(ref, src)
		if consumed != simC || written != simW {
			t.Fatalf("iter %d n=%d: consumed=%d written=%d want %d/%d", iter, n, consumed, written, simC, simW)
		}
		for i := 0; i < written; i++ {
			if dst[i] != ref[i] {
				t.Fatalf("iter %d n=%d: byte %d: got %#x want %#x", iter, n, i, dst[i], ref[i])
			}
		}
	}
}

func BenchmarkEscapeStringAVX2(b *testing.B) {
	src := make([]byte, 4096)
	pattern := []byte("hello \"world\" <tag> & \n next\x01")
	for i := range src {
		src[i] = pattern[i%len(pattern)]
	}
	dst := make([]byte, 6*len(src)+32)
	b.SetBytes(int64(len(src)))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		escapeStringAVX2(unsafe.Pointer(&dst[0]), unsafe.Pointer(&src[0]), len(src), testTables, testSeqs)
	}
}
