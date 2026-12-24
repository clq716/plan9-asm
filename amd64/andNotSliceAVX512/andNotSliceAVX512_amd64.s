//go:build amd64 && !appengine
// +build amd64,!appengine

#include "textflag.h"

// func andNotSliceAVX512(dst, a, b []uint64)
// VPANDN negates its first source and only the second may come from
// memory, so b goes into the register and a is read from memory:
// "VPANDNQ (SI), Zb, Zb" gives (NOT b) AND a = a &^ b.
TEXT ·andNotSliceAVX512(SB), NOSPLIT, $0-72
	MOVQ dst_base+0(FP), DX
	MOVQ a_base+24(FP), SI
	MOVQ a_len+32(FP), BX
	MOVQ b_base+48(FP), DI
	MOVQ  BX, CX
	SHRQ  $5, CX
	TESTQ CX, CX
	JZ    andnot_tail

andnot_loop:
	VMOVDQU64 (DI), Z0
	VMOVDQU64 64(DI), Z1
	VMOVDQU64 128(DI), Z2
	VMOVDQU64 192(DI), Z3
	VPANDNQ (SI), Z0, Z0
	VPANDNQ 64(SI), Z1, Z1
	VPANDNQ 128(SI), Z2, Z2
	VPANDNQ 192(SI), Z3, Z3
	VMOVDQU64 Z0, (DX)
	VMOVDQU64 Z1, 64(DX)
	VMOVDQU64 Z2, 128(DX)
	VMOVDQU64 Z3, 192(DX)
	ADDQ $256, SI
	ADDQ $256, DI
	ADDQ $256, DX
	DECQ CX
	JNZ  andnot_loop

andnot_tail:
	ANDQ $31, BX
	JZ   andnot_done

andnot_scalar:
	MOVQ (DI), R9
	NOTQ R9
	ANDQ (SI), R9
	MOVQ R9, (DX)
	ADDQ $8, SI
	ADDQ $8, DI
	ADDQ $8, DX
	DECQ BX
	JNZ  andnot_scalar

andnot_done:
	VZEROUPPER
	RET
