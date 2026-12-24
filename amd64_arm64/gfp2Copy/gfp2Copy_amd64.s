//go:build !purego

#include "textflag.h"

#define res_ptr DI
#define x_ptr SI

// func gfp2Copy(res, a *gfP2)
TEXT ·gfp2Copy(SB),NOSPLIT,$0
	MOVQ res+0(FP), res_ptr
	MOVQ a+8(FP), x_ptr

	CMPB ·supportAVX2+0(SB), $0x01
	JEQ  copygfp2_avx2

	MOVOU (16*0)(x_ptr), X0
	MOVOU (16*1)(x_ptr), X1
	MOVOU (16*2)(x_ptr), X2
	MOVOU (16*3)(x_ptr), X3

	MOVOU X0, (16*0)(res_ptr)
	MOVOU X1, (16*1)(res_ptr)
	MOVOU X2, (16*2)(res_ptr)
	MOVOU X3, (16*3)(res_ptr)
	RET

copygfp2_avx2:
	VMOVDQU (32*0)(x_ptr), Y0
	VMOVDQU (32*1)(x_ptr), Y1

	VMOVDQU Y0, (32*0)(res_ptr)
	VMOVDQU Y1, (32*1)(res_ptr)

	VZEROUPPER
	RET
