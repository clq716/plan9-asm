package s2

import (
	"encoding/binary"
	"errors"
	"fmt"
	"math/rand"
	"strings"
	"testing"
)

const (
	tagLiteral = 0
	tagCopy1   = 1
	tagCopy2   = 2
	tagCopy4   = 3
)

const debug = false

var (
	ErrCorrupt     = errors.New("s2: corrupt input")
	ErrDstTooSmall = errors.New("s2: destination too small")
	ErrTooLarge    = errors.New("s2: too large")
	ErrShortRead   = errors.New("s2: short read")
	ErrShortDst    = errors.New("s2: short dst")
	ErrSkip        = errors.New("s2: skip")
)

// force the pure-Go path inside the embedded reference
var hasAsm = false

// stubs for the sibling converter referenced by the embedded reference
func cvtLZ4sBlockAsm(dst []byte, src []byte) (int, int) { panic("unused") }

// Copyright (c) 2022 Klaus Post. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// LZ4sConverter provides conversion from LZ4s.
// (Intel modified LZ4 Blocks)
// https://cdrdv2-public.intel.com/743912/743912-qat-programmers-guide-v2.0.pdf
// LZ4s is a variant of LZ4 block format. LZ4s should be considered as an intermediate compressed block format.
// The LZ4s format is selected when the application sets the compType to CPA_DC_LZ4S in CpaDcSessionSetupData.
// The LZ4s block returned by the Intel® QAT hardware can be used by an external
// software post-processing to generate other compressed data formats.
// The following table lists the differences between LZ4 and LZ4s block format. LZ4s block format uses
// the same high-level formatting as LZ4 block format with the following encoding changes:
// For Min Match of 4 bytes, Copy length value 1-15 means length 4-18 with 18 bytes adding an extra byte.
// ONLY "Min match of 4 bytes" is supported.
//
// Deprecated: S2 is superseded by github.com/minio/minlz.
type LZ4sConverter struct {
	noAsm bool
}

// ConvertBlock will convert an LZ4s block and append it as an S2
// block without block length to dst.
// The uncompressed size is returned as well.
// dst must have capacity to contain the entire compressed block.
func (l *LZ4sConverter) refConvertBlock(dst, src []byte) ([]byte, int, error) {
	if len(src) == 0 {
		return dst, 0, nil
	}
	const debug = false
	const inline = true
	const lz4MinMatch = 3

	s, d := 0, len(dst)
	dst = dst[:cap(dst)]
	if d == len(dst) {
		if len(src) == 1 && src[0] == 0 {
			// An empty block converts to nothing, so no room is needed.
			return dst[:d], 0, nil
		}
		// No room to write anything; keep a nil dst away from the assembly.
		return nil, 0, ErrDstTooSmall
	}
	if !debug && hasAsm && !l.noAsm {
		res, sz := cvtLZ4sBlockAsm(dst[d:], src)
		if res < 0 {
			const (
				errCorrupt     = -1
				errDstTooSmall = -2
			)
			switch res {
			case errCorrupt:
				return nil, 0, ErrCorrupt
			case errDstTooSmall:
				return nil, 0, ErrDstTooSmall
			default:
				return nil, 0, fmt.Errorf("unexpected result: %d", res)
			}
		}
		if d+sz > len(dst) {
			return nil, 0, ErrDstTooSmall
		}
		return dst[:d+sz], res, nil
	}

	dLimit := len(dst) - 10
	var lastOffset uint16
	var uncompressed int
	if debug {
		fmt.Printf("convert block start: len(src): %d, len(dst):%d \n", len(src), len(dst))
	}

	for {
		if s >= len(src) {
			return dst[:d], 0, ErrCorrupt
		}
		// Read literal info
		token := src[s]
		ll := int(token >> 4)
		ml := int(lz4MinMatch + (token & 0xf))

		// If upper nibble is 15, literal length is extended
		if token >= 0xf0 {
			for {
				s++
				if s >= len(src) {
					if debug {
						fmt.Printf("error reading ll: s (%d) >= len(src) (%d)\n", s, len(src))
					}
					return dst[:d], 0, ErrCorrupt
				}
				val := src[s]
				ll += int(val)
				// Checking per byte keeps ll from overflowing on 32-bit.
				if ll >= len(src)-s {
					return nil, 0, ErrCorrupt
				}
				if val != 255 {
					break
				}
			}
		}
		// Skip past token
		if s+ll >= len(src) {
			if debug {
				fmt.Printf("error literals: s+ll (%d+%d) >= len(src) (%d)\n", s, ll, len(src))
			}
			return nil, 0, ErrCorrupt
		}
		s++
		if ll > 0 {
			// Leave room for a 5-byte literal header and an 8-byte copy.
			if d+ll > len(dst)-13 {
				return nil, 0, ErrDstTooSmall
			}
			if debug {
				fmt.Printf("emit %d literals\n", ll)
			}
			d += emitLiteralGo(dst[d:], src[s:s+ll])
			s += ll
			uncompressed += ll
			if uncompressed < 0 {
				return nil, 0, ErrTooLarge
			}
		}

		// Check if we are done...
		if ml == lz4MinMatch {
			if s == len(src) {
				break
			}
			// 0 bytes.
			continue
		}
		// 2 byte offset
		if s >= len(src)-2 {
			if debug {
				fmt.Printf("s (%d) >= len(src)-2 (%d)", s, len(src)-2)
			}
			return nil, 0, ErrCorrupt
		}
		offset := binary.LittleEndian.Uint16(src[s:])
		s += 2
		if offset == 0 {
			if debug {
				fmt.Printf("error: offset 0, ml: %d, len(src)-s: %d\n", ml, len(src)-s)
			}
			return nil, 0, ErrCorrupt
		}
		if int(offset) > uncompressed {
			if debug {
				fmt.Printf("error: offset (%d)> uncompressed (%d)\n", offset, uncompressed)
			}
			return nil, 0, ErrCorrupt
		}

		if ml == lz4MinMatch+15 {
			for {
				if s >= len(src) {
					if debug {
						fmt.Printf("error reading ml: s (%d) >= len(src) (%d)\n", s, len(src))
					}
					return nil, 0, ErrCorrupt
				}
				val := src[s]
				s++
				ml += int(val)
				// ml and uncompressed can overflow on 32-bit.
				if ml < 0 {
					return nil, 0, ErrTooLarge
				}
				if val != 255 {
					if s >= len(src) {
						if debug {
							fmt.Printf("error reading ml: s (%d) >= len(src) (%d)\n", s, len(src))
						}
						return nil, 0, ErrCorrupt
					}
					break
				}
			}
		}
		if offset == lastOffset {
			if debug {
				fmt.Printf("emit repeat, length: %d, offset: %d\n", ml, offset)
			}
			if !inline {
				d += emitRepeat16(dst[d:], offset, ml)
			} else {
				length := ml
				dst := dst[d:]
				for len(dst) > 5 {
					// Repeat offset, make length cheaper
					length -= 4
					if length <= 4 {
						dst[0] = uint8(length)<<2 | tagCopy1
						dst[1] = 0
						d += 2
						break
					}
					if length < 8 && offset < 2048 {
						// Encode WITH offset
						dst[1] = uint8(offset)
						dst[0] = uint8(offset>>8)<<5 | uint8(length)<<2 | tagCopy1
						d += 2
						break
					}
					if length < (1<<8)+4 {
						length -= 4
						dst[2] = uint8(length)
						dst[1] = 0
						dst[0] = 5<<2 | tagCopy1
						d += 3
						break
					}
					if length < (1<<16)+(1<<8) {
						length -= 1 << 8
						dst[3] = uint8(length >> 8)
						dst[2] = uint8(length >> 0)
						dst[1] = 0
						dst[0] = 6<<2 | tagCopy1
						d += 4
						break
					}
					const maxRepeat = (1 << 24) - 1
					length -= 1 << 16
					left := 0
					if length > maxRepeat {
						left = length - maxRepeat + 4
						length = maxRepeat - 4
					}
					dst[4] = uint8(length >> 16)
					dst[3] = uint8(length >> 8)
					dst[2] = uint8(length >> 0)
					dst[1] = 0
					dst[0] = 7<<2 | tagCopy1
					d += 5
					if left > 0 {
						// The loop condition checks room for the next chunk.
						dst = dst[5:]
						length = left
						continue
					}
					break
				}
			}
		} else {
			if debug {
				fmt.Printf("emit copy, length: %d, offset: %d\n", ml, offset)
			}
			if !inline {
				d += emitCopy16(dst[d:], offset, ml)
			} else {
				length := ml
				dst := dst[d:]
				for len(dst) > 5 {
					// Offset no more than 2 bytes.
					if length > 64 {
						off := 3
						if offset < 2048 {
							// emit 8 bytes as tagCopy1, rest as repeats.
							dst[1] = uint8(offset)
							dst[0] = uint8(offset>>8)<<5 | uint8(8-4)<<2 | tagCopy1
							length -= 8
							off = 2
						} else {
							// Emit a length 60 copy, encoded as 3 bytes.
							// Emit remaining as repeat value (minimum 4 bytes).
							dst[2] = uint8(offset >> 8)
							dst[1] = uint8(offset)
							dst[0] = 59<<2 | tagCopy2
							length -= 60
						}
						// Emit remaining as repeats, at least 4 bytes remain.
						d += off + emitRepeat16(dst[off:], offset, length)
						break
					}
					if length >= 12 || offset >= 2048 {
						// Emit the remaining copy, encoded as 3 bytes.
						dst[2] = uint8(offset >> 8)
						dst[1] = uint8(offset)
						dst[0] = uint8(length-1)<<2 | tagCopy2
						d += 3
						break
					}
					// Emit the remaining copy, encoded as 2 bytes.
					dst[1] = uint8(offset)
					dst[0] = uint8(offset>>8)<<5 | uint8(length-4)<<2 | tagCopy1
					d += 2
					break
				}
			}
			lastOffset = offset
		}
		uncompressed += ml
		if uncompressed < 0 {
			return nil, 0, ErrTooLarge
		}
		if d > dLimit {
			return nil, 0, ErrDstTooSmall
		}
	}

	return dst[:d], uncompressed, nil
}

// ConvertBlockSnappy will convert an LZ4s block and append it
// as a Snappy block without block length to dst.
// The uncompressed size is returned as well.
// dst must have capacity to contain the entire compressed block.
func (l *LZ4sConverter) refConvertBlockSnappy(dst, src []byte) ([]byte, int, error) {
	if len(src) == 0 {
		return dst, 0, nil
	}
	const debug = false
	const lz4MinMatch = 3

	s, d := 0, len(dst)
	dst = dst[:cap(dst)]
	if d == len(dst) {
		if len(src) == 1 && src[0] == 0 {
			// An empty block converts to nothing, so no room is needed.
			return dst[:d], 0, nil
		}
		// No room to write anything; keep a nil dst away from the assembly.
		return nil, 0, ErrDstTooSmall
	}
	// Use assembly when possible
	if !debug && hasAsm && !l.noAsm {
		res, sz := cvtLZ4sBlockSnappyAsm(dst[d:], src)
		if res < 0 {
			const (
				errCorrupt     = -1
				errDstTooSmall = -2
			)
			switch res {
			case errCorrupt:
				return nil, 0, ErrCorrupt
			case errDstTooSmall:
				return nil, 0, ErrDstTooSmall
			default:
				return nil, 0, fmt.Errorf("unexpected result: %d", res)
			}
		}
		if d+sz > len(dst) {
			return nil, 0, ErrDstTooSmall
		}
		return dst[:d+sz], res, nil
	}

	dLimit := len(dst) - 10
	var uncompressed int
	if debug {
		fmt.Printf("convert block start: len(src): %d, len(dst):%d \n", len(src), len(dst))
	}

	for {
		if s >= len(src) {
			return nil, 0, ErrCorrupt
		}
		// Read literal info
		token := src[s]
		ll := int(token >> 4)
		ml := int(lz4MinMatch + (token & 0xf))

		// If upper nibble is 15, literal length is extended
		if token >= 0xf0 {
			for {
				s++
				if s >= len(src) {
					if debug {
						fmt.Printf("error reading ll: s (%d) >= len(src) (%d)\n", s, len(src))
					}
					return nil, 0, ErrCorrupt
				}
				val := src[s]
				ll += int(val)
				// Checking per byte keeps ll from overflowing on 32-bit.
				if ll >= len(src)-s {
					return nil, 0, ErrCorrupt
				}
				if val != 255 {
					break
				}
			}
		}
		// Skip past token
		if s+ll >= len(src) {
			if debug {
				fmt.Printf("error literals: s+ll (%d+%d) >= len(src) (%d)\n", s, ll, len(src))
			}
			return nil, 0, ErrCorrupt
		}
		s++
		if ll > 0 {
			if d+ll > dLimit {
				return nil, 0, ErrDstTooSmall
			}
			if debug {
				fmt.Printf("emit %d literals\n", ll)
			}
			d += emitLiteralGo(dst[d:], src[s:s+ll])
			s += ll
			uncompressed += ll
			if uncompressed < 0 {
				return nil, 0, ErrTooLarge
			}
		}

		// Check if we are done...
		if ml == lz4MinMatch {
			if s == len(src) {
				break
			}
			// 0 bytes.
			continue
		}
		// 2 byte offset
		if s >= len(src)-2 {
			if debug {
				fmt.Printf("s (%d) >= len(src)-2 (%d)", s, len(src)-2)
			}
			return nil, 0, ErrCorrupt
		}
		offset := binary.LittleEndian.Uint16(src[s:])
		s += 2
		if offset == 0 {
			if debug {
				fmt.Printf("error: offset 0, ml: %d, len(src)-s: %d\n", ml, len(src)-s)
			}
			return nil, 0, ErrCorrupt
		}
		if int(offset) > uncompressed {
			if debug {
				fmt.Printf("error: offset (%d)> uncompressed (%d)\n", offset, uncompressed)
			}
			return nil, 0, ErrCorrupt
		}

		if ml == lz4MinMatch+15 {
			for {
				if s >= len(src) {
					if debug {
						fmt.Printf("error reading ml: s (%d) >= len(src) (%d)\n", s, len(src))
					}
					return nil, 0, ErrCorrupt
				}
				val := src[s]
				s++
				ml += int(val)
				// ml and uncompressed can overflow on 32-bit.
				if ml < 0 {
					return nil, 0, ErrTooLarge
				}
				if val != 255 {
					if s >= len(src) {
						if debug {
							fmt.Printf("error reading ml: s (%d) >= len(src) (%d)\n", s, len(src))
						}
						return nil, 0, ErrCorrupt
					}
					break
				}
			}
		}
		if debug {
			fmt.Printf("emit copy, length: %d, offset: %d\n", ml, offset)
		}
		length := ml
		// d += emitCopyNoRepeat(dst[d:], int(offset), ml)
		for length > 0 {
			if d >= dLimit {
				return nil, 0, ErrDstTooSmall
			}

			// Offset no more than 2 bytes.
			if length > 64 {
				// Emit a length 64 copy, encoded as 3 bytes.
				dst[d+2] = uint8(offset >> 8)
				dst[d+1] = uint8(offset)
				dst[d+0] = 63<<2 | tagCopy2
				length -= 64
				d += 3
				continue
			}
			if length >= 12 || offset >= 2048 || length < 4 {
				// Emit the remaining copy, encoded as 3 bytes.
				dst[d+2] = uint8(offset >> 8)
				dst[d+1] = uint8(offset)
				dst[d+0] = uint8(length-1)<<2 | tagCopy2
				d += 3
				break
			}
			// Emit the remaining copy, encoded as 2 bytes.
			dst[d+1] = uint8(offset)
			dst[d+0] = uint8(offset>>8)<<5 | uint8(length-4)<<2 | tagCopy1
			d += 2
			break
		}
		uncompressed += ml
		if uncompressed < 0 {
			return nil, 0, ErrTooLarge
		}
		if d > dLimit {
			return nil, 0, ErrDstTooSmall
		}
	}

	return dst[:d], uncompressed, nil
}



func emitSeqLZ4(blk []byte, lit []byte, hasMatch bool, offset, matchLen int) []byte {
	litLen := len(lit)
	token := byte(0)
	rest := litLen
	if litLen >= 15 {
		token |= 15 << 4
		rest = litLen - 15
	} else {
		token |= byte(litLen) << 4
	}
	blk = append(blk, token)
	if litLen >= 15 {
		for rest >= 255 {
			blk = append(blk, 255)
			rest -= 255
		}
		blk = append(blk, byte(rest))
	}
	blk = append(blk, lit...)
	if hasMatch {
		blk = append(blk, byte(offset), byte(offset>>8))
		ml := matchLen - 4
		if ml >= 15 {
			blk[len(blk)-3] |= 0x0f
			ml -= 15
			for ml >= 255 {
				blk = append(blk, 255)
				ml -= 255
			}
			blk = append(blk, byte(ml))
		} else {
			blk[len(blk)-3] |= byte(ml)
		}
	}
	return blk
}

func buildLZ4Block(rng *rand.Rand, n int) (blk []byte, data []byte) {
	// single token per sequence: [token][litLen ext][literals][offset][ml ext]
	emit := func(lit []byte, off, ml int) {
		litLen := len(lit)
		var tok byte
		rest := litLen
		if litLen >= 15 {
			tok = 0xf0
			rest = litLen - 15
		} else {
			tok = byte(litLen) << 4
		}
		if ml > 0 {
			nib := ml - 4
			if nib >= 15 {
				tok |= 0x0f
			} else {
				tok |= byte(nib)
			}
		}
		blk = append(blk, tok)
		if litLen >= 15 {
			for rest >= 255 {
				blk = append(blk, 255)
				rest -= 255
			}
			blk = append(blk, byte(rest))
		}
		blk = append(blk, lit...)
		data = append(data, lit...)
		if ml > 0 {
			blk = append(blk, byte(off), byte(off>>8))
			if ml-4 >= 15 {
				e := ml - 4 - 15
				for e >= 255 {
					blk = append(blk, 255)
					e -= 255
				}
				blk = append(blk, byte(e))
			}
			for i := 0; i < ml; i++ {
				data = append(data, data[len(data)-off])
			}
		}
	}
	lit := make([]byte, 10)
	rng.Read(lit)
	emit(lit, 8, 17)
	for len(data)+42 < n {
		lit2 := make([]byte, 10)
		rng.Read(lit2)
		emit(lit2, 8, 17)
	}
	tail := make([]byte, 10)
	rng.Read(tail)
	emit(tail, 0, 0)
	return blk, data
}
func TestCvtLZ4sBlockSnappyAsm(t *testing.T) {
	rng := rand.New(rand.NewSource(710))
	for iter := 0; iter < 30; iter++ {
				blk, data := buildLZ4Block(rng, 200+rng.Intn(2000))

		conv := &LZ4sConverter{}
		refDst := make([]byte, 0, len(data)+2048)
		refOut, refU, err := conv.refConvertBlockSnappy(refDst, blk)
		if err != nil {
			t.Fatalf("iter %d: ref: %v", iter, err)
		}

		dst := make([]byte, len(data)+2048)
		u, sz := cvtLZ4sBlockSnappyAsm(dst, blk)
		if u < 0 {
			t.Fatalf("iter %d: asm corrupt (u=%d) len(blk)=%d", iter, u, len(blk))
		}
		if u != refU {
			t.Fatalf("iter %d: uncompressed=%d want %d", iter, u, refU)
		}
		if u != len(data) {
			t.Logf("iter %d: NOTE uncompressed=%d != len(data)=%d", iter, u, len(data))
		}
		if sz <= 0 || sz > len(dst) {
			t.Fatalf("iter %d: bad sz=%d", iter, sz)
		}
		if sz != len(refOut) {
			t.Fatalf("iter %d: sz=%d want %d", iter, sz, len(refOut))
		}
		for i := 0; i < sz; i++ {
			if dst[i] != refOut[i] {
				t.Fatalf("iter %d: out[%d]=%#x want %#x", iter, i, dst[i], refOut[i])
			}
		}
	}
	// deterministic
	blk, _ := buildLZ4Block(rand.New(rand.NewSource(2)), 800)
	dst1 := make([]byte, 4096)
	dst2 := make([]byte, 4096)
	u1, n1 := cvtLZ4sBlockSnappyAsm(dst1, blk)
	u2, n2 := cvtLZ4sBlockSnappyAsm(dst2, blk)
	if u1 != u2 || n1 != n2 {
		t.Fatalf("nondeterministic")
	}
	for i := 0; i < n1; i++ {
		if dst1[i] != dst2[i] {
			t.Fatalf("output differs at %d", i)
		}
	}
}

func BenchmarkCvtLZ4sBlockSnappyAsm(b *testing.B) {
	data := []byte(strings.Repeat("abcdefgh", 2048))
	blk, data := buildLZ4Block(rand.New(rand.NewSource(712)), 16384)
	dst := make([]byte, len(data)+4096)
	b.SetBytes(int64(len(data)))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		cvtLZ4sBlockSnappyAsm(dst, blk)
	}
}







func emitRepeat16(dst []byte, offset uint16, length int) int {
	// Repeat offset, make length cheaper
	length -= 4
	if length <= 4 {
		dst[0] = uint8(length)<<2 | tagCopy1
		dst[1] = 0
		return 2
	}
	if length < 8 && offset < 2048 {
		// Encode WITH offset
		dst[1] = uint8(offset)
		dst[0] = uint8(offset>>8)<<5 | uint8(length)<<2 | tagCopy1
		return 2
	}
	if length < (1<<8)+4 {
		length -= 4
		dst[2] = uint8(length)
		dst[1] = 0
		dst[0] = 5<<2 | tagCopy1
		return 3
	}
	if length < (1<<16)+(1<<8) {
		length -= 1 << 8
		dst[3] = uint8(length >> 8)
		dst[2] = uint8(length >> 0)
		dst[1] = 0
		dst[0] = 6<<2 | tagCopy1
		return 4
	}
	const maxRepeat = (1 << 24) - 1
	length -= 1 << 16
	left := 0
	if length > maxRepeat {
		if len(dst) < 10 {
			// No room for this and the next chunk.
			// Report more than len(dst) so the caller sees dst is full.
			return len(dst) + 1
		}
		left = length - maxRepeat + 4
		length = maxRepeat - 4
	}
	dst[4] = uint8(length >> 16)
	dst[3] = uint8(length >> 8)
	dst[2] = uint8(length >> 0)
	dst[1] = 0
	dst[0] = 7<<2 | tagCopy1
	if left > 0 {
		return 5 + emitRepeat16(dst[5:], offset, left)
	}
	return 5
}

func emitCopy16(dst []byte, offset uint16, length int) int {
	// Offset no more than 2 bytes.
	if length > 64 {
		off := 3
		if offset < 2048 {
			// emit 8 bytes as tagCopy1, rest as repeats.
			dst[1] = uint8(offset)
			dst[0] = uint8(offset>>8)<<5 | uint8(8-4)<<2 | tagCopy1
			length -= 8
			off = 2
		} else {
			// Emit a length 60 copy, encoded as 3 bytes.
			// Emit remaining as repeat value (minimum 4 bytes).
			dst[2] = uint8(offset >> 8)
			dst[1] = uint8(offset)
			dst[0] = 59<<2 | tagCopy2
			length -= 60
		}
		// Emit remaining as repeats, at least 4 bytes remain.
		return off + emitRepeat16(dst[off:], offset, length)
	}
	if length >= 12 || offset >= 2048 {
		// Emit the remaining copy, encoded as 3 bytes.
		dst[2] = uint8(offset >> 8)
		dst[1] = uint8(offset)
		dst[0] = uint8(length-1)<<2 | tagCopy2
		return 3
	}
	// Emit the remaining copy, encoded as 2 bytes.
	dst[1] = uint8(offset)
	dst[0] = uint8(offset>>8)<<5 | uint8(length-4)<<2 | tagCopy1
	return 2
}

func emitLiteralGo(dst, lit []byte) int {
	if len(lit) == 0 {
		return 0
	}
	i, n := 0, uint(len(lit)-1)
	switch {
	case n < 60:
		dst[0] = uint8(n)<<2 | tagLiteral
		i = 1
	case n < 1<<8:
		dst[1] = uint8(n)
		dst[0] = 60<<2 | tagLiteral
		i = 2
	case n < 1<<16:
		dst[2] = uint8(n >> 8)
		dst[1] = uint8(n)
		dst[0] = 61<<2 | tagLiteral
		i = 3
	case n < 1<<24:
		dst[3] = uint8(n >> 16)
		dst[2] = uint8(n >> 8)
		dst[1] = uint8(n)
		dst[0] = 62<<2 | tagLiteral
		i = 4
	default:
		dst[4] = uint8(n >> 24)
		dst[3] = uint8(n >> 16)
		dst[2] = uint8(n >> 8)
		dst[1] = uint8(n)
		dst[0] = 63<<2 | tagLiteral
		i = 5
	}
	return i + copy(dst[i:], lit)
}
