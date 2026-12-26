// Origin: macState from golang/crypto, internal/poly1305/sum_generic.go (BSD-3-Clause).

// Copyright 2018 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package poly1305

type macState struct {
	// h is the main accumulator. It is to be interpreted modulo 2¹³⁰ - 5, but
	// can grow larger during and after rounds. It must, however, remain below
	// 2 * (2¹³⁰ - 5).
	h [3]uint64
	// r and s are the private key components.
	r [2]uint64
	s [2]uint64
}

// update absorbs msg into the accumulator: h = (h + block) * r mod 2¹³⁰ - 5 for each
// 16 bytes, with a 1 behind the last byte of each block. msg may have any
// length and alignment; the last block may be shorter. r must be clamped and h[2]
// at most 7, which holds for every h this function returns: the new h is less than
// 2 * (2¹³⁰ - 5). For messages of 256 bytes or more its words can differ from amd64
// by a multiple of 2¹³⁰ - 5.
//
//go:noescape
func update(state *macState, msg []byte)
