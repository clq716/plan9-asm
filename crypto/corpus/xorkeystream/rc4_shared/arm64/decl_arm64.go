// Origin: the declaration after golang/go, src/crypto/rc4/rc4_asm.go (BSD-3-Clause).

// Copyright 2013 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package rc4

// xorKeyStream XORs the n bytes at src with the RC4 keystream, writes them to dst and
// updates state, i and j. Every word of state must be less than 256; it need not be a
// permutation, all zero (a Cipher after Reset) also gives the result of the Go version.
// If n <= 0 nothing is accessed. dst may overlap src if it starts at or before it. Any
// other overlap may give wrong results. No alignment is needed.
//
//go:noescape
func xorKeyStream(dst, src *byte, n int, state *[256]uint32, i, j *uint8)
