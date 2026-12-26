//go:build !purego

#include "textflag.h"

#define res_ptr R0
#define a_ptr R1

/* ---------------------------------------*/
// func gfp2Copy(res, a *gfP2)
TEXT ·gfp2Copy(SB),NOSPLIT,$0
	MOVD res+0(FP), res_ptr
	MOVD a+8(FP), a_ptr

	VLD1	(a_ptr), [V0.B16, V1.B16, V2.B16, V3.B16]
	VST1	[V0.B16, V1.B16, V2.B16, V3.B16], (res_ptr)

	RET
