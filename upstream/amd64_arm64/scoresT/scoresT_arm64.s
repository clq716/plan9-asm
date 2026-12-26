#include "textflag.h"

// func scoresT(q, kt *float32, np int, out *float32)
// out[u] = Σ q[i]*kt[i*np+u] for i < 32, u < np, np a multiple of 16.
TEXT ·scoresT(SB), NOSPLIT, $0-32
	MOVD q+0(FP), R0
	MOVD kt+8(FP), R1
	MOVD np+16(FP), R2
	MOVD out+24(FP), R3
	LSL  $2, R2, R4 // a row of kt in bytes
	CBZ  R2, tdone
tblock:
	VEOR V0.B16, V0.B16, V0.B16
	VEOR V1.B16, V1.B16, V1.B16
	VEOR V2.B16, V2.B16, V2.B16
	VEOR V3.B16, V3.B16, V3.B16
	MOVD R0, R5
	MOVD R1, R6
	MOVD $32, R7
trow:
	VLD1R.P 4(R5), [V16.S4]
	VLD1    (R6), [V8.S4, V9.S4, V10.S4, V11.S4]
	ADD     R4, R6, R6
	VFMLA   V16.S4, V8.S4, V0.S4
	VFMLA   V16.S4, V9.S4, V1.S4
	VFMLA   V16.S4, V10.S4, V2.S4
	VFMLA   V16.S4, V11.S4, V3.S4
	SUB     $1, R7
	CBNZ    R7, trow
	VST1.P  [V0.S4, V1.S4, V2.S4, V3.S4], 64(R3)
	ADD     $64, R1
	SUB     $16, R2
	CBNZ    R2, tblock
tdone:
	RET
