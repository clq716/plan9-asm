// https://github.com/usbarmory/tamago
//
// Copyright (c) The TamaGo Authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.


// func Read8(addr uint32) uint8
TEXT ·Read8(SB),$0-9
	MOVL	addr+0(FP), AX
	MOVBLZX	(AX), BX
	MOVB	BX, ret+8(FP)

	RET
