// Origin: the declaration after golang/crypto, salsa20/salsa/salsa20_amd64.go (BSD-3-Clause).

// Copyright 2012 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package salsa

// salsa2020XORKeyStream XORs the n bytes at in with the Salsa20/20 keystream of the
// 32 bytes at key and the 16 bytes at nonce and writes them to out. Bytes 8-15 of
// nonce are the little-endian 64-bit block counter of the first block; the
// memory is not updated. n may be 0; in and out are then not accessed. out may
// overlap in if it starts at or before it, on amd64 only at the same place or at
// least 256 bytes before. Any other overlap may give wrong results. No alignment is
// needed.
//
//go:noescape
func salsa2020XORKeyStream(out, in *byte, n uint64, nonce, key *byte)
