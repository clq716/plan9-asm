//go:build arm64

#include "textflag.h"

// Merges the 128 bytes at off(R1) into a0..a7 where the mask V28 is set.
#define merge(off, a0, a1, a2, a3, a4, a5, a6, a7) \
	FLDPQ	(off+0)(R1), (F16, F17)   \
	VBIT	V28.B16, V16.B16, a0.B16 \
	VBIT	V28.B16, V17.B16, a1.B16 \
	FLDPQ	(off+32)(R1), (F18, F19)  \
	VBIT	V28.B16, V18.B16, a2.B16 \
	VBIT	V28.B16, V19.B16, a3.B16 \
	FLDPQ	(off+64)(R1), (F20, F21)  \
	VBIT	V28.B16, V20.B16, a4.B16 \
	VBIT	V28.B16, V21.B16, a5.B16 \
	FLDPQ	(off+96)(R1), (F22, F23)  \
	VBIT	V28.B16, V22.B16, a6.B16 \
	VBIT	V28.B16, V23.B16, a7.B16

// Replaces the result in V0-V3 by a0..a3 if the low bits of idx-1 are V27.
#define pick(a0, a1, a2, a3) \
	VADD	V26.S4, V27.S4, V27.S4 \
	VCMEQ	V25.S4, V27.S4, V28.S4 \
	VBIT	V28.B16, a0.B16, V0.B16 \
	VBIT	V28.B16, a1.B16, V1.B16 \
	VBIT	V28.B16, a2.B16, V2.B16 \
	VBIT	V28.B16, a3.B16, V3.B16

// func p256SelectBase(point, table []uint64, idx int)
//
// Every entry is loaded and merged under a mask. Four entries share the mask
// (idx-1)>>2 == counter and go into four separate accumulators; at the end the
// two low bits of idx-1 pick one of the four.
TEXT ·p256SelectBase(SB), NOSPLIT, $0-56
	MOVD	point_base+0(FP), R0
	MOVD	table_base+24(FP), R1
	MOVD	idx+48(FP), R2
	SUBW	$1, R2
	LSRW	$2, R2, R3
	ANDW	$3, R2
	MOVD	$1, R4
	VDUP	R3, V24.S4
	VDUP	R2, V25.S4
	VDUP	R4, V26.S4
	VEOR	V27.B16, V27.B16, V27.B16
	VEOR	V0.B16, V0.B16, V0.B16
	VEOR	V1.B16, V1.B16, V1.B16
	VEOR	V2.B16, V2.B16, V2.B16
	VEOR	V3.B16, V3.B16, V3.B16
	VEOR	V4.B16, V4.B16, V4.B16
	VEOR	V5.B16, V5.B16, V5.B16
	VEOR	V6.B16, V6.B16, V6.B16
	VEOR	V7.B16, V7.B16, V7.B16
	VEOR	V8.B16, V8.B16, V8.B16
	VEOR	V9.B16, V9.B16, V9.B16
	VEOR	V10.B16, V10.B16, V10.B16
	VEOR	V11.B16, V11.B16, V11.B16
	VEOR	V12.B16, V12.B16, V12.B16
	VEOR	V13.B16, V13.B16, V13.B16
	VEOR	V14.B16, V14.B16, V14.B16
	VEOR	V15.B16, V15.B16, V15.B16
	MOVD	$16, R5

loop:
	VCMEQ	V24.S4, V27.S4, V28.S4
	VADD	V26.S4, V27.S4, V27.S4
	merge(0, V0, V1, V2, V3, V4, V5, V6, V7)
	merge(128, V8, V9, V10, V11, V12, V13, V14, V15)
	ADD	$256, R1
	SUB	$1, R5
	CBNZ	R5, loop

	VEOR	V27.B16, V27.B16, V27.B16
	pick(V4, V5, V6, V7)
	pick(V8, V9, V10, V11)
	pick(V12, V13, V14, V15)
	FSTPQ	(F0, F1), 0(R0)
	FSTPQ	(F2, F3), 32(R0)
	RET
