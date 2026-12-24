// https://github.com/usbarmory/tamago
//
// Copyright (c) The TamaGo Authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.


// func Write8(addr uint32, val uint8)
TEXT ·Write8(SB),$0-5
	MOVL	addr+0(FP), AX
	MOVBLZX	val+4(FP), BX

	MOVB	BX, (AX)

	RET
