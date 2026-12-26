// https://github.com/usbarmory/tamago
//
// Copyright (c) The TamaGo Authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.


// func Write8(addr uint32, val uint8)
TEXT ·Write8(SB),$0-5
	MOVWU	addr+0(FP), R0
	MOVBU	val+4(FP), R1

	MOVB	R1, (R0)

	RET
