package deflate

import (
	"math/rand"
	"testing"
	"unsafe"
)

// Types and table layout restored from FastGo huffcodes.go:
//   histogram.distanceCodes [31]uint32: bits 0-15 code, 16-23 extraBitsCount, 24-31 length
//   histogram.literalCodes [513]uint32: bits 0-23 code, 24-31 length
//   distCode(dist) for dist>=31 reads literalCodes[dist-31] through the
//   contiguous array layout (31*4 = 124 byte offset used by the asm gather).
type histogram struct {
	distanceCodes [31]uint32
	literalCodes  [513]uint32
}

type token uint32

func tokenExtract(c token) (litLen, dist, distExtra uint32) {
	litLen = uint32(c) & ((1 << 10) - 1)
	dist = (uint32(c) >> 10) & ((1 << 9) - 1)
	distExtra = uint32(c) >> 19
	return
}

type BitBuf struct {
	output []byte
	idx    int
	bits   uint64
	bitLen int
}

func litCode(h *histogram, litlen uint32) (code uint32, count uint32) {
	code = h.literalCodes[litlen]
	count = code >> 24
	code = code & 0xffffff
	return
}

func distCode(h *histogram, dist uint32) (code, count, extraCount uint32) {
	// Same pointer arithmetic as upstream huffcodes.go distCode.
	code = *(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&h.distanceCodes[0])) + uintptr(dist*4)))
	count = code >> 16
	extraCount = count & 0xff
	count = count >> 8
	code = code & 0xffff
	return
}

// refEncodeTokens is upstream encode_other.go encodeTokens (scalar reference).
func refEncodeTokens(hist *histogram, tokens []token, buf *BitBuf) (tokenNum int) {
	if len(tokens) == 0 {
		return 0
	}
	output := buf.output
	end := len(output) - 8
	var (
		idx    int    = buf.idx
		bits   uint64 = buf.bits
		bitLen int    = buf.bitLen
	)
	if end <= idx {
		return 0
	}
	var extraCount uint32
	tokenIdx := 0
	for tokenIdx = range tokens {
		t := tokens[tokenIdx]
		litlen, dist, extra := tokenExtract(t)
		code, count := litCode(hist, litlen)
		bits |= uint64(code) << bitLen
		bitLen += int(count)
		if bitLen > 64 {
			*(*uint64)(unsafe.Pointer(&output[idx])) = bits
			idx += 8
			bitLen -= 64
			bits = uint64(code) >> (uint64(count) - uint64(bitLen))
		}
		code, count, extraCount = distCode(hist, dist)
		bits |= uint64(code) << bitLen
		bitLen += int(count)
		if bitLen > 64 {
			*(*uint64)(unsafe.Pointer(&output[idx])) = bits
			idx += 8
			bitLen -= 64
			bits = uint64(code) >> (uint64(count) - uint64(bitLen))
		}
		code = extra
		count = extraCount
		bits |= uint64(code) << bitLen
		bitLen += int(count)
		if bitLen > 64 {
			*(*uint64)(unsafe.Pointer(&output[idx])) = bits
			idx += 8
			bitLen -= 64
			bits = uint64(code) >> (uint64(count) - uint64(bitLen))
		}
		if idx >= end {
			break
		}
	}
	buf.idx = idx
	buf.bits = bits
	buf.bitLen = bitLen
	return tokenIdx + 1
}

// makeHist builds a histogram with the FastGo field layout: literal codes
// [0..285] with lengths 7..9 (plus expandCodes replication into 265..512),
// distance codes 30 entries with 5-bit codes and RFC 1951 extra-bit counts.
func makeHist(rng *rand.Rand) *histogram {
	h := &histogram{}
	lens := make([]uint32, 286)
	for i := 0; i < 144; i++ {
		lens[i] = 8
	}
	for i := 144; i < 256; i++ {
		lens[i] = 9
	}
	for i := 256; i < 280; i++ {
		lens[i] = 7
	}
	for i := 280; i < 286; i++ {
		lens[i] = 8
	}
	var blCount [16]int
	for _, l := range lens {
		blCount[l]++
	}
	var nextCode [16]uint32
	code := uint32(0)
	for bits := 1; bits <= 15; bits++ {
		code = (code + uint32(blCount[bits-1])) << 1
		nextCode[bits] = code
	}
	for i := 0; i < 286; i++ {
		l := lens[i]
		h.literalCodes[i] = nextCode[l] | l<<24
		nextCode[l]++
	}
	// distance codes: 30 symbols of 5 bits, extra-bit counts per RFC 1951
	distExtra := [30]uint32{0, 0, 0, 0, 1, 1, 2, 2, 3, 3, 4, 4, 5, 5, 6, 6, 7, 7, 8, 8, 9, 9, 10, 10, 11, 11, 12, 12, 13, 13}
	for d := 0; d < 30; d++ {
		h.distanceCodes[d] = uint32(d) | distExtra[d]<<16 | 5<<24
	}
	h.distanceCodes[30] = 0
	// upstream expandCodes: duplicate the length-symbol codes into 265..512
	var origin [285 - 265 + 1]uint32
	copy(origin[:], h.literalCodes[265:])
	offset := 0
	idx := 0
	for bits := 1; bits <= 5; bits++ {
		for i := 0; i < 4; i++ {
			code := origin[idx]
			length := code >> 24
			code = code & 0xffffff
			idx++
			for j := 0; j < 1<<bits; j++ {
				ncode := code | uint32(j)<<length
				nlength := length + uint32(bits)
				h.literalCodes[265+offset] = ncode | nlength<<24
				offset++
			}
		}
	}
	h.literalCodes[512] = origin[20]
	// preserve extra-bit counts in bits 16-23 and set counts in bits 24-31
	x := 4
	for i := uint32(1); i <= 13; i++ {
		h.distanceCodes[x] |= i << 16
		h.distanceCodes[x+1] |= i << 16
		x += 2
	}
	// keep code/count parts valid (the asm reads code bits0-15, extra 16-23, count 24-31)
	for d := 0; d < 30; d++ {
		h.distanceCodes[d] = (h.distanceCodes[d] & 0x00ff0000) | uint32(d) | 5<<24
	}
	h.distanceCodes[30] = 0
	return h
}

func makeTokens(rng *rand.Rand, n int) []token {
	t := make([]token, n)
	distExtra := [30]uint32{0, 0, 0, 0, 1, 1, 2, 2, 3, 3, 4, 4, 5, 5, 6, 6, 7, 7, 8, 8, 9, 9, 10, 10, 11, 11, 12, 12, 13, 13}
	for i := range t {
		switch rng.Intn(3) {
		case 0:
			// literal: litlen 0..255, dist = InvalidDist (30), extra 0
			t[i] = token(uint32(rng.Intn(256)) | 30<<10)
		case 1:
			// match: length symbol 257..511, dist symbol 0..29, extra fits extraCount
			ls := uint32(257 + rng.Intn(255))
			ds := uint32(rng.Intn(30))
			extra := uint32(0)
			if ec := distExtra[ds]; ec > 0 {
				extra = uint32(rng.Intn(1 << ec))
			}
			t[i] = token(ls | ds<<10 | extra<<(10+9))
		default:
			// two-literal token: litlen 0..255, dist = 31+second literal (reads literalCodes[dist-31]), extra 0
			t[i] = token(uint32(rng.Intn(256)) | uint32(31+rng.Intn(256))<<10)
		}
	}
	t = append(t, token(uint32(256)|30<<10)) // end-of-block
	return t
}

// logicalBits returns the complete bit stream implied by a BitBuf state
// (whole output bytes plus the pending LSB-first bits).
func logicalBits(buf *BitBuf) ([]byte, int) {
	total := buf.idx*8 + buf.bitLen
	out := make([]byte, (total+7)/8)
	copy(out, buf.output[:buf.idx])
	for i := 0; i < buf.bitLen; i++ {
		if (buf.bits>>uint(i))&1 != 0 {
			out[buf.idx+i/8] |= 1 << uint(i%8)
		}
	}
	return out, total
}

// expectedTokens returns the token count the asm processes for the given
// token count under the upstream caller's token reserve (V3: groups of 8,
// reserve 16 tokens by pointer comparison; V4: groups of 16, reserve 32).
func expectedTokens(v4 bool, n int) int {
	if v4 {
		if n <= 32 {
			return 0
		}
		return 16 * (((n - 32) / 16) + 1)
	}
	if n <= 64 {
		return 0
	}
	return 8 * (((n - 16) / 8) + 1)
}

func TestEncodeTokens(t *testing.T) {
	rng := rand.New(rand.NewSource(482))
	for iter := 0; iter < 64; iter++ {
		hist := makeHist(rng)
		n := 80 + rng.Intn(300)
		tokens := makeTokens(rng, n)
		outLen := 8*len(tokens) + 256
		gotBuf := &BitBuf{output: make([]byte, outLen)}
		gotN := encodeTokensArchV3(hist, tokens, gotBuf)
		wantN := expectedTokens(false, len(tokens))
		if gotN != wantN {
			t.Fatalf("iter %d: tokenNum=%d want %d (len=%d)", iter, gotN, wantN, len(tokens))
		}
		// Scalar reference over the same prefix, from the same starting state.
		wantBuf := &BitBuf{output: make([]byte, outLen)}
		if refN := refEncodeTokens(hist, tokens[:gotN], wantBuf); refN != gotN {
			t.Fatalf("iter %d: ref consumed %d want %d", iter, refN, gotN)
		}
		gotBits, gotTotal := logicalBits(gotBuf)
		wantBits, wantTotal := logicalBits(wantBuf)
		if gotTotal != wantTotal {
			t.Fatalf("iter %d: total bits = %d want %d", iter, gotTotal, wantTotal)
		}
		for i := 0; i < len(wantBits); i++ {
			if gotBits[i] != wantBits[i] {
				t.Fatalf("iter %d: bitstream byte %d = %#x want %#x", iter, i, gotBits[i], wantBits[i])
			}
		}
		// Upper-level tail: feed the remaining tokens to the scalar encoder
		// from the asm's state and compare the completed stream with a full
		// scalar encode of all tokens.
		refEncodeTokens(hist, tokens[gotN:], gotBuf)
		fullBuf := &BitBuf{output: make([]byte, outLen)}
		refEncodeTokens(hist, tokens, fullBuf)
		gotFull, gotFullTotal := logicalBits(gotBuf)
		wantFull, wantFullTotal := logicalBits(fullBuf)
		if gotFullTotal != wantFullTotal {
			t.Fatalf("iter %d: completed total bits = %d want %d", iter, gotFullTotal, wantFullTotal)
		}
		for i := 0; i < len(wantFull); i++ {
			if gotFull[i] != wantFull[i] {
				t.Fatalf("iter %d: completed byte %d = %#x want %#x", iter, i, gotFull[i], wantFull[i])
			}
		}
	}
	// Entry guards: too few tokens / too small output buffer must return 0.
	hist := makeHist(rand.New(rand.NewSource(7)))
	shortTokens := makeTokens(rand.New(rand.NewSource(8)), 20)
	buf := &BitBuf{output: make([]byte, 4096)}
	if got := encodeTokensArchV3(hist, shortTokens, buf); got != 0 {
		t.Fatalf("short tokens: tokenNum=%d want 0", got)
	}
	longTokens := makeTokens(rand.New(rand.NewSource(9)), 200)
	smallBuf := &BitBuf{output: make([]byte, 24)}
	if got := encodeTokensArchV3(hist, longTokens, smallBuf); got != 0 {
		t.Fatalf("small output: tokenNum=%d want 0", got)
	}
}

func BenchmarkEncodeTokens(b *testing.B) {
	rng := rand.New(rand.NewSource(483))
	hist := makeHist(rng)
	tokens := makeTokens(rng, 4096)
	buf := &BitBuf{output: make([]byte, 8*len(tokens)+256)}
	b.SetBytes(int64(len(tokens) * 4))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		buf.idx, buf.bitLen, buf.bits = 0, 0, 0
		encodeTokensArchV3(hist, tokens, buf)
	}
	b.StopTimer()
	if buf.idx == 0 {
		b.Fatalf("benchmark produced no output")
	}
}
