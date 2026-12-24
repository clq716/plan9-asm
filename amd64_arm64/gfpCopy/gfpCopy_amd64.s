//go:build !purego

#include "textflag.h"

#define res_ptr DI
#define x_ptr SI

// func gfpCopy(res, a *gfP)
TEXT ·gfpCopy(SB),NOSPLIT,$0
	MOVQ res+0(FP), res_ptr
	MOVQ a+8(FP), x_ptr

	CMPB ·supportAVX2+0(SB), $0x01
	JEQ  copygfp_avx2

	MOVOU (16*0)(x_ptr), X0
	MOVOU (16*1)(x_ptr), X1

	MOVOU X0, (16*0)(res_ptr)
	MOVOU X1, (16*1)(res_ptr)

	RET

copygfp_avx2:
	VMOVDQU (x_ptr), Y0
	VMOVDQU Y0, (res_ptr)
	VZEROUPPER
	RET
