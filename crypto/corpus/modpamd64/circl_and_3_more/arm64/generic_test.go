//go:build arm64 || plan9_record

// Origin: cloudflare/circl, math/fp25519/fp_generic.go (BSD-3-Clause).

// Copyright (c) 2019 Cloudflare. All rights reserved. BSD-3-Clause, see the LICENSE of cloudflare/circl.
// The plain Go code circl uses on machines without assembly, for comparison only.

package fp25519

import (
	"encoding/binary"
	"math/bits"
)

func portModp(x *Elt) {
	x0 := binary.LittleEndian.Uint64(x[0*8 : 1*8])
	x1 := binary.LittleEndian.Uint64(x[1*8 : 2*8])
	x2 := binary.LittleEndian.Uint64(x[2*8 : 3*8])
	x3 := binary.LittleEndian.Uint64(x[3*8 : 4*8])

	// CX = C[255] ? 38 : 19
	cx := uint64(19) << (x3 >> 63)
	// PUT BIT 255 IN CARRY FLAG AND CLEAR
	x3 &^= 1 << 63

	x0, c0 := bits.Add64(x0, cx, 0)
	x1, c1 := bits.Add64(x1, 0, c0)
	x2, c2 := bits.Add64(x2, 0, c1)
	x3, _ = bits.Add64(x3, 0, c2)

	// TEST FOR BIT 255 AGAIN; ONLY TRIGGERED ON OVERFLOW MODULO 2^255-19
	// cx = C[255] ? 0 : 19
	cx = uint64(19) &^ (-(x3 >> 63))
	// CLEAR BIT 255
	x3 &^= 1 << 63

	x0, c0 = bits.Sub64(x0, cx, 0)
	x1, c1 = bits.Sub64(x1, 0, c0)
	x2, c2 = bits.Sub64(x2, 0, c1)
	x3, _ = bits.Sub64(x3, 0, c2)

	binary.LittleEndian.PutUint64(x[0*8:1*8], x0)
	binary.LittleEndian.PutUint64(x[1*8:2*8], x1)
	binary.LittleEndian.PutUint64(x[2*8:3*8], x2)
	binary.LittleEndian.PutUint64(x[3*8:4*8], x3)
}
