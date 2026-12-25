// Origin: golang/go, src/crypto/internal/fips140/sha512/sha512.go and sha512block_asm.go (BSD-3-Clause).

// Copyright 2009 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package sha512

import "crypto"

const chunk = 128

type digest struct {
	h        [8]uint64
	x        [chunk]byte
	nx       int
	len      uint64
	function crypto.Hash
}

// block runs the SHA-512 compression function over the whole 128-byte blocks of p
// and adds the result into dig.h, the only memory it writes. A trailing partial
// block is ignored, so any length including 0 is valid and p needs no alignment.
// p must not overlap dig.h. The CPU must have the SHA-512 instructions.
//
//go:noescape
func block(dig *digest, p []byte)
