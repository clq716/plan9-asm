// Origin: golang/go, src/crypto/internal/fips140/sha256/sha256.go and sha256block_asm.go (BSD-3-Clause).

// Copyright 2009 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package notsha256

const (
	chunk = 64
	init0 = 0x6A09E667
	init1 = 0xBB67AE85
	init2 = 0x3C6EF372
	init3 = 0xA54FF53A
	init4 = 0x510E527F
	init5 = 0x9B05688C
	init6 = 0x1F83D9AB
	init7 = 0x5BE0CD19
)

type digest struct {
	h   [8]uint32
	x   [chunk]byte
	nx  int
	len uint64
}

// block runs the SHA-256 compression function over the whole 64-byte blocks of p
// and adds the result into dig.h, the only memory it writes. A trailing partial
// block is ignored, so any length including 0 is valid and p needs no alignment.
// p must not overlap dig.h. The CPU must have the SHA-256 instructions.
//
//go:noescape
func block(dig *digest, p []byte)
