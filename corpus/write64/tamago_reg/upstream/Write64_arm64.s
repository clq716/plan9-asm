// https://github.com/usbarmory/tamago
//
// Copyright (c) The TamaGo Authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.


// func Write64(addr uint64, val uint64)
TEXT ·Write64(SB),$0-16
	MOVD	addr+0(FP), R0
	MOVD	val+8(FP), R1

	MOVD	R1, (R0)

	RET
