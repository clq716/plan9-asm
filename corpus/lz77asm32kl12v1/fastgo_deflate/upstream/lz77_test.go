package deflate

import (
	"math/bits"
	"math/rand"
	"testing"
	"unsafe"
)

type histogram struct {
	distanceCodes [31]uint32
	literalCodes  [513]uint32
}

type level1context struct {
	table       [1 << 12]uint16
	hist        histogram
	windowLevel int
}

type token uint32

const invalidDist = 30

func newToken(litLen, dist, extra uint32) token {
	return token(litLen | (dist << 10) | (extra << (10 + 9)))
}

func getDistSymbol(dist uint32) (sym uint32, extraBits uint32) {
	if dist <= 2 {
		return dist - 1, 0
	}
	dist--
	msb := 32 - bits.LeadingZeros32(dist)
	numExtraBits := uint32(msb - 2)
	extraBits = dist & ((1 << numExtraBits) - 1)
	dist >>= numExtraBits
	sym = dist + 2*numExtraBits
	return sym, extraBits
}

func hash4(data uint32) uint32 {
	const prime = 0xB2D06057
	var hash uint64
	hash = uint64(data)
	hash *= prime
	hash >>= 16
	hash *= prime
	hash >>= 16
	return uint32(hash)
}

func loadU32(b []byte, i int) uint32 {
	return *(*uint32)(unsafe.Pointer(&b[i]))
}

func loadU64(b []byte, i int) uint64 {
	return *(*uint64)(unsafe.Pointer(&b[i]))
}

func compare(input []byte, prev, curr int, maxLength int) (match int) {
	if maxLength < 8 {
		return 0
	}
	max := maxLength & (^0x7)
	i := 0
	for ; i < max; i += 8 {
		test := loadU64(input, prev+i)
		test ^= loadU64(input, curr+i)
		if test != 0 {
			return i + bits.TrailingZeros64(test)/8
		}
	}
	return max
}

const minMatch = 4

// upstream lz77.go lz77, the pure Go reference (flush controls the literal
// drain of the tail).
func refLz77(flush bool, table []uint16, mask uint32, historySize int, hist *histogram, input []byte, processed int, offset int, tokens []token, maxToken int) (nOffset int, ntokens []token) {
	relative := processed - offset
	end := len(input) - 8
	for offset < end {
		fourBytes := loadU32(input, offset)
		hash := hash4(fourBytes) & mask
		lookup := table[hash]
		dist := uint32(uint16(relative+offset)-lookup) & 0xffff
		table[hash] = uint16(offset + relative)
		if uint32(dist-1) < uint32(historySize) {
			prev := offset - int(dist)
			var matchLength int
			test := loadU64(input, prev)
			test ^= loadU64(input, offset)
			if test != 0 {
				matchLength = bits.TrailingZeros64(test) / 8
			} else {
				matchLength = compare(input, prev+8, offset+8, end-offset-8) + 8
			}
			if matchLength >= minMatch {
				for i := 0; i < 3; i++ {
					fourBytes := loadU32(input, offset+i)
					hash := hash4(fourBytes) & mask
					table[hash] = uint16(relative + offset + i)
				}
				lengthSymbol := matchLength + 254
				distSymbol, extraBits := getDistSymbol(dist)
				tokens = append(tokens, newToken(uint32(lengthSymbol), uint32(distSymbol), uint32(extraBits)))
				offset += matchLength
				hist.literalCodes[lengthSymbol]++
				hist.distanceCodes[distSymbol]++
				if len(tokens) > maxToken {
					return offset, tokens
				}
				continue
			}
		}
		offset++
		lit := fourBytes & 0xff
		tokens = append(tokens, newToken(lit, invalidDist, 0))
		hist.literalCodes[lit]++
		if len(tokens) > maxToken {
			return offset, tokens
		}
	}
	if flush {
		for offset < len(input) {
			lit := input[offset]
			tokens = append(tokens, newToken(uint32(lit), invalidDist, 0))
			hist.literalCodes[lit]++
			offset++
			if len(tokens) > maxToken {
				return offset, tokens
			}
		}
	}
	return offset, tokens
}

type item struct {
	lit  byte
	isMt bool
	mt   int
	md   int
}

func decodeTokens(tokens []token) []item {
	var out []item
	for _, c := range tokens {
		litLen := uint32(c) & ((1 << 10) - 1)
		dist := (uint32(c) >> 10) & ((1 << 9) - 1)
		distExtra := uint32(c) >> 19
		if dist == invalidDist {
			out = append(out, item{lit: byte(litLen)})
			continue
		}
		if dist > 30 {
			out = append(out, item{lit: byte(litLen)}, item{lit: byte(dist - 31)})
			continue
		}
		var disttable = [30]uint32{1, 2, 3, 4, 5, 7, 9, 13, 17, 25, 33, 49, 65, 97, 129, 193, 257, 385, 513, 769, 1025, 1537, 2049, 3073, 4097, 6145, 8193, 12289, 16385, 24577}
		out = append(out, item{isMt: true, mt: int(litLen) - 254, md: int(disttable[dist] + distExtra)})
	}
	return out
}

func TestLz7732kL12V1(t *testing.T) {
	rng := rand.New(rand.NewSource(480))
	for iter := 0; iter < 30; iter++ {
		n := 64 + rng.Intn(512)
		input := make([]byte, n)
		rng.Read(input)
		if iter%2 == 0 && n > 64 {
			copy(input[32:], input[:32])
		}
		gotCtx := &level1context{windowLevel: 15}
		gotTokens := make([]token, 0, 1<<15)
		asmOff, gotTokens := lz77Asm32kL12V1(gotCtx, input, 0, 0, gotTokens, 1<<15-4)
		asmOff, gotTokens = refLz77(true, gotCtx.table[:], 1<<12-1, 1<<15, &gotCtx.hist, input, asmOff, asmOff, gotTokens, 1<<15)
		if asmOff != len(input) {
			t.Fatalf("iter %d n=%d: offset=%d want %d", iter, n, asmOff, len(input))
		}
		// the token stream must losslessly reconstruct the input
		items := decodeTokens(gotTokens)
		out := make([]byte, 0, n)
		for i, it := range items {
			if it.isMt {
				if it.mt < 3 || it.mt > 258 || it.md < 1 || it.md > 1<<15 || it.md > len(out) {
					t.Fatalf("iter %d: item %d invalid match len=%d dist=%d pos=%d", iter, i, it.mt, it.md, len(out))
				}
				for j := 0; j < it.mt; j++ {
					out = append(out, out[len(out)-it.md])
				}
			} else {
				out = append(out, it.lit)
			}
		}
		if string(out) != string(input) {
			t.Fatalf("iter %d n=%d: reconstruction mismatch (items=%d out=%d)", iter, n, len(items), len(out))
		}
	}
}

func BenchmarkLz7732kL12V1(b *testing.B) {
	rng := rand.New(rand.NewSource(481))
	input := make([]byte, 32*1024)
	rng.Read(input)
	copy(input[1024:], input[:1024])
	ctx := &level1context{windowLevel: 15}
	tokens := make([]token, 0, 1<<16)
	b.SetBytes(int64(len(input)))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for j := range ctx.table {
			ctx.table[j] = 0
		}
		ctx.hist = histogram{}
		tokens = tokens[:0]
		off, tokens := lz77Asm32kL12V1(ctx, input, 0, 0, tokens, 1<<15-4)
		refLz77(true, ctx.table[:], 1<<12-1, 15, &ctx.hist, input, off, off, tokens, 1<<15)
	}
}
