// +build amd64,!generic

#include "textflag.h"
/*	 | end													*/


TEXT ·_neg(SB), NOSPLIT, $0-16
	// |
	MOVQ a+8(FP), DI

	// |
	MOVQ $0x8508c00000000001, R8
	MOVQ $0x170b5d4430000000, R9
	MOVQ $0x1ef3622fba094800, R10
	MOVQ $0x1a22d9f300f5138f, R11
	MOVQ $0xc63b05c06ca1493b, R12
	MOVQ $0x01ae3a4617c510ea, R13
	SUBQ (DI), R8
	SBBQ 8(DI), R9
	SBBQ 16(DI), R10
	SBBQ 24(DI), R11
	SBBQ 32(DI), R12
	SBBQ 40(DI), R13

	// |
	MOVQ c+0(FP), DI
	MOVQ R8, (DI)
	MOVQ R9, 8(DI)
	MOVQ R10, 16(DI)
	MOVQ R11, 24(DI)
	MOVQ R12, 32(DI)
	MOVQ R13, 40(DI)
	RET
