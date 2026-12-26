//go:build amd64 && !appengine
// +build amd64,!appengine

#include "textflag.h"

// func xorSliceAVX512(dst, a, b []uint64)
TEXT ·xorSliceAVX512(SB), NOSPLIT, $0-72
	MOVQ dst_base+0(FP), DX
	MOVQ a_base+24(FP), SI
	MOVQ a_len+32(FP), BX
	MOVQ b_base+48(FP), DI
	MOVQ  BX, CX
	SHRQ  $5, CX
	TESTQ CX, CX
	JZ    xor_tail

xor_loop:
	VMOVDQU64 (SI), Z0
	VMOVDQU64 64(SI), Z1
	VMOVDQU64 128(SI), Z2
	VMOVDQU64 192(SI), Z3
	VPXORQ (DI), Z0, Z0
	VPXORQ 64(DI), Z1, Z1
	VPXORQ 128(DI), Z2, Z2
	VPXORQ 192(DI), Z3, Z3
	VMOVDQU64 Z0, (DX)
	VMOVDQU64 Z1, 64(DX)
	VMOVDQU64 Z2, 128(DX)
	VMOVDQU64 Z3, 192(DX)
	ADDQ $256, SI
	ADDQ $256, DI
	ADDQ $256, DX
	DECQ CX
	JNZ  xor_loop

xor_tail:
	ANDQ $31, BX
	JZ   xor_done

xor_scalar:
	MOVQ (SI), R9
	XORQ (DI), R9
	MOVQ R9, (DX)
	ADDQ $8, SI
	ADDQ $8, DI
	ADDQ $8, DX
	DECQ BX
	JNZ  xor_scalar

xor_done:
	VZEROUPPER
	RET
