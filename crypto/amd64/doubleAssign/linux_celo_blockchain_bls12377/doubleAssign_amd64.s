// +build amd64,!generic

#include "textflag.h"
/*	 | end													*/


// single-precision doubling
// a' = (2 * a) % p
TEXT ·doubleAssign(SB), NOSPLIT, $0-8
	// |
	MOVQ a+0(FP), DI

	MOVQ (DI), R8
	MOVQ 8(DI), R9
	MOVQ 16(DI), R10
	MOVQ 24(DI), R11
	MOVQ 32(DI), R12
	MOVQ 40(DI), R13
	ADDQ R8, R8
	ADCQ R9, R9
	ADCQ R10, R10
	ADCQ R11, R11
	ADCQ R12, R12
	ADCQ R13, R13

	// |
	MOVQ R8, R14
	MOVQ R9, R15
	MOVQ R10, CX
	MOVQ R11, DX
	MOVQ R12, SI
	MOVQ R13, BX
	MOVQ $0x8508c00000000001, AX
	SUBQ AX, R14
	MOVQ $0x170b5d4430000000, AX
	SBBQ AX, R15
	MOVQ $0x1ef3622fba094800, AX
	SBBQ AX, CX
	MOVQ $0x1a22d9f300f5138f, AX
	SBBQ AX, DX
	MOVQ $0xc63b05c06ca1493b, AX
	SBBQ AX, SI
	MOVQ $0x01ae3a4617c510ea, AX
	SBBQ AX, BX
	CMOVQCC R14, R8
	CMOVQCC R15, R9
	CMOVQCC CX, R10
	CMOVQCC DX, R11
	CMOVQCC SI, R12
	CMOVQCC BX, R13

	MOVQ R8, (DI)
	MOVQ R9, 8(DI)
	MOVQ R10, 16(DI)
	MOVQ R11, 24(DI)
	MOVQ R12, 32(DI)
	MOVQ R13, 40(DI)
	RET
