// Origin: intel/fastgo, compress/flate/decode_arm64.s (BSD-3-Clause).

// Copyright (c) 2024, Intel Corporation.
// SPDX-License-Identifier: BSD-3-Clause

// Package upstream has the arm64 decoder of intel/fastgo for comparison.
package upstream

import "unsafe"

// rfcLookupTable has the distance table of the original at the same place.
var rfcLookupTable = struct {
	_         [32]uint8
	DistStart [32]uint16
}{
	DistStart: [32]uint16{
		0x0001, 0x0002, 0x0003, 0x0004, 0x0005, 0x0007, 0x0009, 0x000d,
		0x0011, 0x0019, 0x0021, 0x0031, 0x0041, 0x0061, 0x0081, 0x00c1,
		0x0101, 0x0181, 0x0201, 0x0301, 0x0401, 0x0601, 0x0801, 0x0c01,
		0x1001, 0x1801, 0x2001, 0x3001, 0x4001, 0x6001, 0x0000, 0x0000,
	},
}

// Decode has the arguments of decodeHuffmanAsmArchV3.
//
//go:noescape
func Decode(state unsafe.Pointer, output []byte, offset int) (written int, errno int)
