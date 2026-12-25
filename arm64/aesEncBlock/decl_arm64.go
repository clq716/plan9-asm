// Origin: the declaration after golang/go, src/crypto/aes/aes_gcm.go (BSD-3-Clause).

// Copyright 2015 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package aes

// aesEncBlock encrypts the 16 bytes at src with the expanded AES key ks, whose
// words hold the round keys in memory order, and stores 16 bytes at dst.
// len(ks) must be 44, 52 or 60 (AES-128, 192, 256) and is not checked. dst may
// equal src. The CPU must have the AES instructions.
//
//go:noescape
func aesEncBlock(dst, src *[16]byte, ks []uint32)
