package s2

import (
	"encoding/binary"
	"fmt"
	"strconv"
	"math/rand"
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

// wrap varint header + decode, verifying asm output decodes back to src
func verifyRoundTrip(t *testing.T, tag string, dst []byte, d int, src []byte) {
	t.Helper()
	var hdr [10]byte
	n := binary.PutUvarint(hdr[:], uint64(len(src)))
	full := append(hdr[:n], dst[:d]...)
	decoded := make([]byte, len(src))
	if code := refS2Decode(decoded, full[n:]); code != 0 {
		t.Fatalf("%s: decode error code %d (d=%d len(src)=%d)", tag, code, d, len(src))
	}
	for i := range decoded {
		if decoded[i] != src[i] {
			t.Fatalf("%s: decoded[%d]=%#x want %#x", tag, i, decoded[i], src[i])
		}
	}
}

func makeTestSrc(rng *rand.Rand, n int) []byte {
	// mix of literals and repeats to exercise match search
	src := make([]byte, n)
	words := make([][]byte, 12)
	for i := range words {
		words[i] = make([]byte, 3+rng.Intn(30))
		rng.Read(words[i])
	}
	pos := 0
	for pos < n {
		w := words[rng.Intn(len(words))]
		if pos+len(w) > n {
			copy(src[pos:], w[:n-pos])
			break
		}
		copy(src[pos:], w)
		pos += len(w)
		if rng.Intn(3) == 0 && pos < n {
			// back-reference region (repeat earlier bytes)
			off := 1 + rng.Intn(pos)
			l := 4 + rng.Intn(40)
			for i := 0; i < l && pos < n; i++ {
				src[pos] = src[pos-off]
				pos++
			}
		}
	}
	return src
}

func TestEncodeBetterBlockAsm4MB(t *testing.T) {
	rng := rand.New(rand.NewSource(700))
	for iter := 0; iter < 30; iter++ {
		src := makeTestSrc(rng, 64+rng.Intn(2000))
		dst := make([]byte, len(src)+64)
		tmp := &[589824]byte{}
		d := encodeBetterBlockAsm4MB(dst, src, tmp)
		if d <= 0 || d > len(dst) {
			t.Fatalf("iter %d: bad d=%d", iter, d)
		}
		verifyRoundTrip(t, "random", dst[:d], d, src)
		// determinism
		dst2 := make([]byte, len(src)+64)
		tmp2 := &[589824]byte{}
		d2 := encodeBetterBlockAsm4MB(dst2, src, tmp2)
		if d2 != d {
			t.Fatalf("iter %d: nondeterministic length d=%d d2=%d", iter, d, d2)
		}
		for i := 0; i < d; i++ {
			if dst[i] != dst2[i] {
				t.Fatalf("iter %d: output differs at %d", iter, i)
			}
		}
	}
	// highly repetitive input (repeat path)
	src := make([]byte, 8192)
	pattern := []byte("the quick brown fox jumps over the lazy dog. ")
	for i := 0; i < len(src); i += len(pattern) {
		n := len(pattern)
		if i+n > len(src) {
			n = len(src) - i
		}
		copy(src[i:], pattern[:n])
	}
	dst := make([]byte, len(src)+64)
	tmp := &[589824]byte{}
	d := encodeBetterBlockAsm4MB(dst, src, tmp)
	verifyRoundTrip(t, "repeat", dst[:d], d, src)
	if d >= len(src) {
		t.Fatalf("repetitive input not compressed: d=%d src=%d", d, len(src))
	}
}

func BenchmarkEncodeBetterBlockAsm4MB(b *testing.B) {
	src := make([]byte, 262144)
	rng := rand.New(rand.NewSource(701))
	pos := 0
	for pos < len(src) {
		chunk := make([]byte, 16+rng.Intn(64))
		rng.Read(chunk)
		c := chunk
		if pos+len(c) > len(src) {
			c = c[:len(src)-pos]
		}
		copy(src[pos:], c)
		pos += len(c)
	}
	dst := make([]byte, len(src)+64)
	tmp := &[589824]byte{}
	b.SetBytes(int64(len(src)))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		encodeBetterBlockAsm4MB(dst, src, tmp)
	}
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
