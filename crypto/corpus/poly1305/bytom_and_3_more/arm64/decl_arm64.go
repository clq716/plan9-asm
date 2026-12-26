// Origin: the declaration after golang/crypto, poly1305/sum_amd64.go (BSD-3-Clause).

// Copyright 2012 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package poly1305

// poly1305 writes the Poly1305 tag of the mlen bytes at m to out. The first half of
// key is clamped here. mlen may be 0; m is then not accessed. No alignment is
// needed, and out may overlap m or key.
//
//go:noescape
func poly1305(out *[16]byte, m *byte, mlen uint64, key *[32]byte)
