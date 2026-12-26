// https://github.com/usbarmory/tamago
//
// Copyright (c) The TamaGo Authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.

// func Move(dst uint32, src uint32)
TEXT ·Move(SB),$0-8
	MOVWU	dst+0(FP), R0
	MOVWU	src+4(FP), R1

	// copy src to dst
	MOVWU	(R1), R3
	MOVWU	R3, (R0)

	// zero out src
	MOVWU	$0, R3
	MOVWU	R3, (R1)

	RET
