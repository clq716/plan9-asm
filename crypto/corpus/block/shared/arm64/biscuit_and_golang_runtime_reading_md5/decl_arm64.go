// Origin: golang/go, src/crypto/md5/md5.go and md5block_decl.go (BSD-3-Clause).

// Copyright 2009 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package md5

const chunk = 64

type digest struct {
	s   [4]uint32
	x   [chunk]byte
	nx  int
	len uint64
}

// block runs the MD5 compression function over the whole 64-byte blocks of p
// and adds the result into dig.s, the only memory it writes. A trailing partial
// block is ignored, so any length including 0 is valid and p needs no alignment.
// p must not overlap dig.s.
//
//go:noescape
func block(dig *digest, p []byte)
