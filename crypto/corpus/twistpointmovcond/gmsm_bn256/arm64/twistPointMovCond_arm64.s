//go:build !purego

#include "textflag.h"

#define res_ptr R0
#define a_ptr R1
#define b_ptr R2

/* ---------------------------------------*/
// func twistPointMovCond(res, a, b *twistPoint, cond int)
// If cond == 0 res=b, else res=a
TEXT ·twistPointMovCond(SB),NOSPLIT,$0
	MOVD	res+0(FP), res_ptr
	MOVD	a+8(FP), a_ptr
	MOVD	b+16(FP), b_ptr
	MOVD	cond+24(FP), R3

	VEOR V0.B16, V0.B16, V0.B16
	VMOV R3, V1.S4
	VCMEQ V0.S4, V1.S4, V2.S4

	VLD1.P (64)(a_ptr), [V3.B16, V4.B16, V5.B16, V6.B16]
	VLD1.P (64)(b_ptr), [V7.B16, V8.B16, V9.B16, V10.B16]
	VBIT V2.B16, V7.B16, V3.B16
	VBIT V2.B16, V8.B16, V4.B16
	VBIT V2.B16, V9.B16, V5.B16
	VBIT V2.B16, V10.B16, V6.B16
	VST1.P [V3.B16, V4.B16, V5.B16, V6.B16], (64)(res_ptr)

	VLD1.P (64)(a_ptr), [V3.B16, V4.B16, V5.B16, V6.B16]
	VLD1.P (64)(b_ptr), [V7.B16, V8.B16, V9.B16, V10.B16]
	VBIT V2.B16, V7.B16, V3.B16
	VBIT V2.B16, V8.B16, V4.B16
	VBIT V2.B16, V9.B16, V5.B16
	VBIT V2.B16, V10.B16, V6.B16
	VST1.P [V3.B16, V4.B16, V5.B16, V6.B16], (64)(res_ptr)

	VLD1.P (64)(a_ptr), [V3.B16, V4.B16, V5.B16, V6.B16]
	VLD1.P (64)(b_ptr), [V7.B16, V8.B16, V9.B16, V10.B16]
	VBIT V2.B16, V7.B16, V3.B16
	VBIT V2.B16, V8.B16, V4.B16
	VBIT V2.B16, V9.B16, V5.B16
	VBIT V2.B16, V10.B16, V6.B16
	VST1.P [V3.B16, V4.B16, V5.B16, V6.B16], (64)(res_ptr)

	VLD1 (a_ptr), [V3.B16, V4.B16, V5.B16, V6.B16]
	VLD1 (b_ptr), [V7.B16, V8.B16, V9.B16, V10.B16]
	VBIT V2.B16, V7.B16, V3.B16
	VBIT V2.B16, V8.B16, V4.B16
	VBIT V2.B16, V9.B16, V5.B16
	VBIT V2.B16, V10.B16, V6.B16
	VST1 [V3.B16, V4.B16, V5.B16, V6.B16], (res_ptr)

	RET
