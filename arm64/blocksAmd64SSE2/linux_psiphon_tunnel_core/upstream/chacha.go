// Origin: golang/crypto, chacha20/chacha_arm64.go (BSD-3-Clause).

// Copyright 2018 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build arm64

// Package upstream holds the ChaCha20 assembly of golang.org/x/crypto as a benchmark baseline.
package upstream

//go:noescape
func xorKeyStreamVX(dst, src []byte, key *[8]uint32, nonce *[3]uint32, counter *uint32)

// XORKeyStream handles whole groups of 256 bytes.
func XORKeyStream(dst, src []byte, key *[8]uint32, nonce *[3]uint32, counter *uint32) {
	xorKeyStreamVX(dst, src, key, nonce, counter)
}
