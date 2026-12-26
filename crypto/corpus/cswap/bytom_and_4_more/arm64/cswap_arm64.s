//go:build arm64

#include "textflag.h"

// func cswap(inout *[5]uint64, v uint64)
// With m = -v (all ones for v = 1, zero for v = 0), the bits selected by m are
// exchanged between bytes 0..79 and bytes 80..159 at inout: t = (a^b)&m,
// a ^= t, b ^= t, as in the amd64 original. No branch depends on v.
TEXT ·cswap(SB), NOSPLIT, $0-16
	MOVD	inout+0(FP), R0
	MOVD	v+8(FP), R1
	FLDPQ	(R0), (F0, F1)
	FLDPQ	32(R0), (F2, F3)
	FMOVQ	64(R0), F4
	FLDPQ	80(R0), (F5, F6)
	FLDPQ	112(R0), (F7, F8)
	FMOVQ	144(R0), F9
	NEG	R1, R1
	VDUP	R1, V20.D2
	VEOR	V0.B16, V5.B16, V10.B16
	VEOR	V1.B16, V6.B16, V11.B16
	VEOR	V2.B16, V7.B16, V12.B16
	VEOR	V3.B16, V8.B16, V13.B16
	VEOR	V4.B16, V9.B16, V14.B16
	VAND	V20.B16, V10.B16, V10.B16
	VAND	V20.B16, V11.B16, V11.B16
	VAND	V20.B16, V12.B16, V12.B16
	VAND	V20.B16, V13.B16, V13.B16
	VAND	V20.B16, V14.B16, V14.B16
	VEOR	V10.B16, V0.B16, V0.B16
	VEOR	V11.B16, V1.B16, V1.B16
	VEOR	V12.B16, V2.B16, V2.B16
	VEOR	V13.B16, V3.B16, V3.B16
	VEOR	V14.B16, V4.B16, V4.B16
	VEOR	V10.B16, V5.B16, V5.B16
	VEOR	V11.B16, V6.B16, V6.B16
	VEOR	V12.B16, V7.B16, V7.B16
	VEOR	V13.B16, V8.B16, V8.B16
	VEOR	V14.B16, V9.B16, V9.B16
	FSTPQ	(F0, F1), (R0)
	FSTPQ	(F2, F3), 32(R0)
	FMOVQ	F4, 64(R0)
	FSTPQ	(F5, F6), 80(R0)
	FSTPQ	(F7, F8), 112(R0)
	FMOVQ	F9, 144(R0)
	RET
