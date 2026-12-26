package deflate

import "testing"

// Type layouts copied from upstream intel/fastgo
// compress/flate/internal/deflate/{huffcodes.go,bitbuf.go} so the assembly
// field offsets (literalCodes at +124, output/idx/bits/bitLen at
// 0/8/24/32/40) match exactly.

type histogram struct {
	distanceCodes [31]uint32
	literalCodes  [256 + 1 + (258 - 3 + 1)]uint32 // lit[0,255] | eob[256] | len[3,258]
}

type BitBuf struct {
	output []byte
	idx    int
	bits   uint64
	bitLen int
}

// refPack packs literal codes sequentially into a byte stream (source: the
// algorithm of the upstream pure-Go fallback encodeBytes). Returns the byte
// stream, the number of whole bytes written, and the leftover bits.
func refPack(h *histogram, in []byte) ([]byte, int, uint64, int) {
	out := make([]byte, 4*len(in)+8)
	var acc uint64
	nbits := 0
	pos := 0
	for _, b := range in {
		acc |= uint64(h.literalCodes[b]&0xffffff) << uint(nbits)
		nbits += int(h.literalCodes[b] >> 24)
		for nbits >= 8 {
			out[pos] = byte(acc)
			acc >>= 8
			nbits -= 8
			pos++
		}
	}
	return out, pos, acc, nbits
}

// makeTable assigns canonical Huffman codes for per-symbol lengths (<=15)
// and fills the packed literalCodes table: code | length<<24.
func makeTable(lengths []uint32) histogram {
	var h histogram
	var blCount [16]int
	var nextCode [16]int
	for _, l := range lengths {
		if l == 0 {
			continue
		}
		blCount[l]++
	}
	code := 0
	for bits := 1; bits <= 15; bits++ {
		code = (code + blCount[bits-1]) << 1
		nextCode[bits] = code
	}
	for sym, l := range lengths {
		if l == 0 {
			continue
		}
		c := uint32(nextCode[l])
		nextCode[l]++
		h.literalCodes[sym] = c | uint32(l)<<24
	}
	return h
}

func fillIn(in []byte) {
	seed := uint64(0x12345678)
	for i := range in {
		seed = seed*6364136223846793005 + 1442695040888963407
		in[i] = byte(seed >> 33)
	}
}

func TestEncodeHuffmansArchV4ShortInput(t *testing.T) {
	// input <= 32 bytes or output <= 56 bytes must return 0 and touch nothing.
	var h histogram
	for i := range h.literalCodes {
		h.literalCodes[i] = uint32(i) | 8<<24
	}
	in := make([]byte, 32)
	buf := &BitBuf{output: make([]byte, 256)}
	if got := encodeHuffmansArchV4(&h, in, buf); got != 0 {
		t.Fatalf("ret = %d, want 0 for 32-byte input", got)
	}
	if buf.idx != 0 || buf.bits != 0 || buf.bitLen != 0 {
		t.Fatalf("buf mutated: %+v", buf)
	}
	if got := encodeHuffmansArchV4(&h, make([]byte, 64), &BitBuf{output: make([]byte, 56)}); got != 0 {
		t.Fatalf("ret = %d, want 0 for 56-byte output", got)
	}
}

func TestEncodeHuffmansArchV4All8BitCodes(t *testing.T) {
	// 256 symbols with 8-bit codes code==symbol: the packed bitstream is
	// exactly the input byte sequence over the consumed prefix.
	var h histogram
	for i := range h.literalCodes {
		h.literalCodes[i] = uint32(i) | 8<<24
	}
	in := make([]byte, 64)
	for i := range in {
		in[i] = byte(i * 7 % 256)
	}
	buf := &BitBuf{output: make([]byte, 256)}
	got := encodeHuffmansArchV4(&h, in, buf)
	want := 16 * ((len(in)-32)/16 + 1) // asm consumes one extra 16-byte block after ptr <= len-32
	if got != want {
		t.Fatalf("ret = %d, want %d", got, want)
	}
	for i := 0; i < buf.idx; i++ {
		if buf.output[i] != in[i] {
			t.Fatalf("output[%d] = %#x, want %#x", i, buf.output[i], in[i])
		}
	}
	if buf.idx != want {
		t.Fatalf("buf.idx = %d, want %d", buf.idx, want)
	}
}

func TestEncodeHuffmansArchV4MixedCodes(t *testing.T) {
	// Mixed code lengths, checked against an independent sequential
	// bit-packing reference.
	// valid prefix code: Kraft sum = 8/16 + 16/64 + 32/128 = 1
	lengths := make([]uint32, 256)
	for i := range lengths {
		if i < 8 {
			lengths[i] = 4
		} else if i < 24 {
			lengths[i] = 6
		} else if i < 56 {
			lengths[i] = 7
		}
	}
	h := makeTable(lengths)
	in := make([]byte, 96)
	fillIn(in)

	ref, _, _, _ := refPack(&h, in)

	buf := &BitBuf{output: make([]byte, 256)}
	got := encodeHuffmansArchV4(&h, in, buf)
	want := 16 * ((len(in)-32)/16 + 1)
	if got != want {
		t.Fatalf("ret = %d, want %d", got, want)
	}
	// flushed bytes must be the reference stream prefix
	for i := 0; i < buf.idx; i++ {
		if buf.output[i] != ref[i] {
			t.Fatalf("output[%d] = %#x, want %#x", i, buf.output[i], ref[i])
		}
	}
	// leftover bits must be the exact continuation of the reference stream.
	totalBits := 0
	for _, b := range in[:got] {
		totalBits += int(lengths[b])
	}
	if totalBits != 8*buf.idx+buf.bitLen {
		t.Fatalf("bit accounting: totalBits=%d, 8*idx+bitLen=%d", totalBits, 8*buf.idx+buf.bitLen)
	}
	if buf.bitLen > 0 {
		start := uint(8 * buf.idx)
		end := uint(totalBits)
		var window uint64
		var acc uint64
		nb := 0
		pos := uint(0)
		for _, b := range in[:got] {
			acc |= uint64(h.literalCodes[b]&0xffffff) << uint(nb)
			nb += int(lengths[b])
			for nb >= 8 {
				bitHi := pos + 8
				if bitHi > start && pos < end {
					lo := pos
					if lo < start {
						lo = start
					}
					hi := bitHi
					if hi > end {
						hi = end
					}
					if hi > lo {
						window |= (uint64(acc&0xff) >> (lo - pos)) << (lo - start)
					}
				}
				pos += 8
				nb -= 8
				acc >>= 8
			}
		}
		mask := uint64(1)<<uint(buf.bitLen) - 1
		if buf.bits&mask != window&mask {
			t.Fatalf("tail bits: got %#x, want %#x (bitLen=%d)", buf.bits&mask, window&mask, buf.bitLen)
		}
	}
}

func BenchmarkEncodeHuffmansArchV4(b *testing.B) {
	lengths := make([]uint32, 256)
	for i := range lengths {
		lengths[i] = 8
	}
	h := makeTable(lengths)
	in := make([]byte, 4096)
	for i := range in {
		in[i] = byte(i)
	}
	buf := &BitBuf{output: make([]byte, 8192)}
	b.SetBytes(int64(len(in)))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		buf.idx, buf.bits, buf.bitLen = 0, 0, 0
		encodeHuffmansArchV4(&h, in, buf)
	}
}
