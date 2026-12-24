package s2

import (
	"fmt"
	"strconv"
	"bytes"
	"testing"
)

const (
	tagLiteral = 0
	tagCopy1 = 1
	tagCopy2 = 2
	tagCopy4 = 3
)

const debug = false

// refS2Decode: verbatim corpus s2 decode_other.go (le.* replaced by encoding/binary)
// Copyright 2016 The Snappy-Go Authors. All rights reserved.
// Copyright (c) 2019 Klaus Post. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// decode writes the decoding of src to dst. It assumes that the varint-encoded
// length of the decompressed bytes has already been read, and that len(dst)
// equals that length.
//
// It returns 0 on success or a decodeErrCodeXxx error code on failure.

func refS2Decode(dst, src []byte) int {
	const debug = false
	if debug {
		fmt.Println("Starting decode, dst len:", len(dst))
	}
	var d, s, length int
	offset := 0

	// As long as we can read at least 5 bytes...
	for s < len(src)-5 {
		// Removing bounds checks is SLOWER, when if doing
		// in := src[s:s+5]
		// Checked on Go 1.18
		switch src[s] & 0x03 {
		case tagLiteral:
			x := uint32(src[s] >> 2)
			switch {
			case x < 60:
				s++
			case x == 60:
				x = uint32(src[s+1])
				s += 2
			case x == 61:
				x = uint32(load16(src, s+1))
				s += 3
			case x == 62:
				// Load as 32 bit and shift down.
				x = load32(src, s)
				x >>= 8
				s += 4
			case x == 63:
				x = load32(src, s+1)
				s += 5
			}
			length = int(x) + 1
			if length > len(dst)-d || length > len(src)-s || (strconv.IntSize == 32 && length <= 0) {
				if debug {
					fmt.Println("corrupt: lit size", length)
				}
				return decodeErrCodeCorrupt
			}
			if debug {
				fmt.Println("literals, length:", length, "d-after:", d+length)
			}

			copy(dst[d:], src[s:s+length])
			d += length
			s += length
			continue

		case tagCopy1:
			s += 2
			toffset := int(uint32(src[s-2])&0xe0<<3 | uint32(src[s-1]))
			length = int(src[s-2]) >> 2 & 0x7
			if toffset == 0 {
				if debug {
					fmt.Print("(repeat) ")
				}
				// keep last offset
				switch length {
				case 5:
					length = int(src[s]) + 4
					s += 1
				case 6:
					length = int(load16(src, s)) + 1<<8
					s += 2
				case 7:
					in := src[s : s+3]
					length = int((uint32(in[2])<<16)|(uint32(in[1])<<8)|uint32(in[0])) + (1 << 16)
					s += 3
				default: // 0-> 4
				}
			} else {
				offset = toffset
			}
			length += 4
		case tagCopy2:
			offset = int(load16(src, s+1))
			length = 1 + int(src[s])>>2
			s += 3

		case tagCopy4:
			offset = int(load32(src, s+1))
			length = 1 + int(src[s])>>2
			s += 5
		}

		if offset <= 0 || d < offset || length > len(dst)-d {
			if debug {
				fmt.Println("corrupt: match, length", length, "offset:", offset, "dst avail:", len(dst)-d, "dst pos:", d)
			}

			return decodeErrCodeCorrupt
		}

		if debug {
			fmt.Println("copy, length:", length, "offset:", offset, "d-after:", d+length)
		}

		// Copy from an earlier sub-slice of dst to a later sub-slice.
		// If no overlap, use the built-in copy:
		if offset > length {
			copy(dst[d:d+length], dst[d-offset:])
			d += length
			continue
		}

		// Unlike the built-in copy function, this byte-by-byte copy always runs
		// forwards, even if the slices overlap. Conceptually, this is:
		//
		// d += forwardCopy(dst[d:d+length], dst[d-offset:])
		//
		// We align the slices into a and b and show the compiler they are the same size.
		// This allows the loop to run without bounds checks.
		a := dst[d : d+length]
		b := dst[d-offset:]
		b = b[:len(a)]
		for i := range a {
			a[i] = b[i]
		}
		d += length
	}

	// Remaining with extra checks...
	for s < len(src) {
		switch src[s] & 0x03 {
		case tagLiteral:
			x := uint32(src[s] >> 2)
			switch {
			case x < 60:
				s++
			case x == 60:
				s += 2
				if uint(s) > uint(len(src)) { // The uint conversions catch overflow from the previous line.
					return decodeErrCodeCorrupt
				}
				x = uint32(src[s-1])
			case x == 61:
				s += 3
				if uint(s) > uint(len(src)) { // The uint conversions catch overflow from the previous line.
					return decodeErrCodeCorrupt
				}
				x = uint32(src[s-2]) | uint32(src[s-1])<<8
			case x == 62:
				s += 4
				if uint(s) > uint(len(src)) { // The uint conversions catch overflow from the previous line.
					return decodeErrCodeCorrupt
				}
				x = uint32(src[s-3]) | uint32(src[s-2])<<8 | uint32(src[s-1])<<16
			case x == 63:
				s += 5
				if uint(s) > uint(len(src)) { // The uint conversions catch overflow from the previous line.
					return decodeErrCodeCorrupt
				}
				x = uint32(src[s-4]) | uint32(src[s-3])<<8 | uint32(src[s-2])<<16 | uint32(src[s-1])<<24
			}
			length = int(x) + 1
			if length > len(dst)-d || length > len(src)-s || (strconv.IntSize == 32 && length <= 0) {
				if debug {
					fmt.Println("corrupt: lit size", length)
				}
				return decodeErrCodeCorrupt
			}
			if debug {
				fmt.Println("literals, length:", length, "d-after:", d+length)
			}

			copy(dst[d:], src[s:s+length])
			d += length
			s += length
			continue

		case tagCopy1:
			s += 2
			if uint(s) > uint(len(src)) { // The uint conversions catch overflow from the previous line.
				return decodeErrCodeCorrupt
			}
			length = int(src[s-2]) >> 2 & 0x7
			toffset := int(uint32(src[s-2])&0xe0<<3 | uint32(src[s-1]))
			if toffset == 0 {
				if debug {
					fmt.Print("(repeat) ")
				}
				// keep last offset
				switch length {
				case 5:
					s += 1
					if uint(s) > uint(len(src)) { // The uint conversions catch overflow from the previous line.
						return decodeErrCodeCorrupt
					}
					length = int(uint32(src[s-1])) + 4
				case 6:
					s += 2
					if uint(s) > uint(len(src)) { // The uint conversions catch overflow from the previous line.
						return decodeErrCodeCorrupt
					}
					length = int(uint32(src[s-2])|(uint32(src[s-1])<<8)) + (1 << 8)
				case 7:
					s += 3
					if uint(s) > uint(len(src)) { // The uint conversions catch overflow from the previous line.
						return decodeErrCodeCorrupt
					}
					length = int(uint32(src[s-3])|(uint32(src[s-2])<<8)|(uint32(src[s-1])<<16)) + (1 << 16)
				default: // 0-> 4
				}
			} else {
				offset = toffset
			}
			length += 4
		case tagCopy2:
			s += 3
			if uint(s) > uint(len(src)) { // The uint conversions catch overflow from the previous line.
				return decodeErrCodeCorrupt
			}
			length = 1 + int(src[s-3])>>2
			offset = int(uint32(src[s-2]) | uint32(src[s-1])<<8)

		case tagCopy4:
			s += 5
			if uint(s) > uint(len(src)) { // The uint conversions catch overflow from the previous line.
				return decodeErrCodeCorrupt
			}
			length = 1 + int(src[s-5])>>2
			offset = int(uint32(src[s-4]) | uint32(src[s-3])<<8 | uint32(src[s-2])<<16 | uint32(src[s-1])<<24)
		}

		if offset <= 0 || d < offset || length > len(dst)-d {
			if debug {
				fmt.Println("corrupt: match, length", length, "offset:", offset, "dst avail:", len(dst)-d, "dst pos:", d)
			}
			return decodeErrCodeCorrupt
		}

		if debug {
			fmt.Println("copy, length:", length, "offset:", offset, "d-after:", d+length)
		}

		// Copy from an earlier sub-slice of dst to a later sub-slice.
		// If no overlap, use the built-in copy:
		if offset > length {
			copy(dst[d:d+length], dst[d-offset:])
			d += length
			continue
		}

		// Unlike the built-in copy function, this byte-by-byte copy always runs
		// forwards, even if the slices overlap. Conceptually, this is:
		//
		// d += forwardCopy(dst[d:d+length], dst[d-offset:])
		//
		// We align the slices into a and b and show the compiler they are the same size.
		// This allows the loop to run without bounds checks.
		a := dst[d : d+length]
		b := dst[d-offset:]
		b = b[:len(a)]
		for i := range a {
			a[i] = b[i]
		}
		d += length
	}

	if d != len(dst) {
		return decodeErrCodeCorrupt
	}
	return 0
}


func load16(b []byte, i int) uint16 { return uint16(b[i]) | uint16(b[i+1])<<8 }
func load32(b []byte, i int) uint32 { return uint32(b[i]) | uint32(b[i+1])<<8 | uint32(b[i+2])<<16 | uint32(b[i+3])<<24 }

const (
	decodeErrCodeUnsupportedLiteralLength = 4 + iota
	decodeErrCodeCorrupt
	decodeErrCodeStartMissing
	decodeErrCodeUnsupported
	decodeErrCodeTrailingData
)

func fillTestBytes(b []byte, seed uint64) {
	for i := range b {
		seed = seed*6364136223846793005 + 1442695040888963407
		b[i] = byte(seed >> 33)
	}
}

func TestEncodeSnappyBetterBlockAsm64K(t *testing.T) {
	var tmp [294912]byte
	fillTestBytes(tmp[:], 42)
	// src length must be inside this variant's dispatch range (upstream encode_asm.go)
	// limits: minNonLiteralBlockSize=32, limit8B=512, limit10B=4096, limit12B=16384
	lit := make([]byte, 50000)
	for i := range lit { lit[i] = byte(i%251 + 1) } // low-compressible
	unit := []byte("the quick brown fox jumps over the lazy dog. ") // 45 bytes
	repn := 444
	repet := bytes.Repeat(unit, repn)
	for len(repet) < 50000 { repet = append(repet, byte(len(repet)%251)) }
	mixed := make([]byte, 50000)
	fillTestBytes(mixed, 2)
	if 50000 > 600 {
		copy(mixed[500:], mixed[300:500])
	}
	if 50000 > 2000 {
		copy(mixed[2000:], mixed[1700:2000])
	}
	zeros := make([]byte, 50000)
	inputs := map[string][]byte{"literal": lit, "repeat": repet, "mixed": mixed, "zeros": zeros}
	for name, src := range inputs {
		dst := make([]byte, len(src)+1+len(src)/8+64)
		d := encodeSnappyBetterBlockAsm64K(dst, src, &tmp)
		// Upstream contract (s2 encode_asm.go): d == 0 means the compressed form
		// would not fit the encode window (incompressible input) and the caller
		// falls back to emitting the block as a single literal. Only d > 0 output
		// carries an encoded block that must round-trip.
		if d < 0 || d > len(dst) {
			t.Fatalf("%s: d = %d, want in [0, %d]", name, d, len(dst))
		}
		if d == 0 {
			t.Logf("%s: incompressible (d=0, caller falls back to literal) - contract ok", name)
			continue
		}
		back := make([]byte, len(src))
		if code := refS2Decode(back, dst[:d]); code != 0 {
			t.Fatalf("%s: decode error code %d (d=%d)", name, code, d)
		}
		if string(back) != string(src) {
			t.Fatalf("%s: roundtrip mismatch (d=%d)", name, d)
		}
	}
}

func BenchmarkEncodeSnappyBetterBlockAsm64K(b *testing.B) {
	var tmp [294912]byte
	src := make([]byte, 50000)
	fillTestBytes(src, 3)
	if 50000 > 4096 {
		copy(src[4096:], src[:1024])
	}
	dst := make([]byte, len(src)+64+len(src)/8)
	b.SetBytes(int64(len(src)))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		encodeSnappyBetterBlockAsm64K(dst, src, &tmp)
	}
}