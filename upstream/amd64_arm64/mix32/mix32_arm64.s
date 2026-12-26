#include "textflag.h"

// func mix32(c, p, v *float32, n int)
// c[i] += Σ p[u]*v[u*32+i] for u < n, i < 32.
TEXT ·mix32(SB), NOSPLIT, $0-32
	MOVD  c+0(FP), R0
	MOVD  p+8(FP), R1
	MOVD  v+16(FP), R2
	MOVD  n+24(FP), R3
	VLD1  (R0), [V0.S4, V1.S4, V2.S4, V3.S4]
	ADD   $64, R0, R4
	VLD1  (R4), [V4.S4, V5.S4, V6.S4, V7.S4]
	CBZ   R3, mdone
mloop:
	VLD1R.P 4(R1), [V16.S4]
	VLD1.P 64(R2), [V8.S4, V9.S4, V10.S4, V11.S4]
	VLD1.P 64(R2), [V12.S4, V13.S4, V14.S4, V15.S4]
	VFMLA V16.S4, V8.S4, V0.S4
	VFMLA V16.S4, V9.S4, V1.S4
	VFMLA V16.S4, V10.S4, V2.S4
	VFMLA V16.S4, V11.S4, V3.S4
	VFMLA V16.S4, V12.S4, V4.S4
	VFMLA V16.S4, V13.S4, V5.S4
	VFMLA V16.S4, V14.S4, V6.S4
	VFMLA V16.S4, V15.S4, V7.S4
	SUB   $1, R3
	CBNZ  R3, mloop
mdone:
	VST1  [V0.S4, V1.S4, V2.S4, V3.S4], (R0)
	VST1  [V4.S4, V5.S4, V6.S4, V7.S4], (R4)
	RET
