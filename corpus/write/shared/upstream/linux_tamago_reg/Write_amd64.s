// https://github.com/usbarmory/tamago
//
// Copyright (c) The TamaGo Authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.


// func Write(addr uint32, val uint32)
TEXT ·Write(SB),$0-8
	MOVL	addr+0(FP), AX
	MOVL	val+4(FP), BX

	MOVL	BX, (AX)

	RET
