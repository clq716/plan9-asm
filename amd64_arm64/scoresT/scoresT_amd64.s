#include "textflag.h"

// func scoresT(q, kt *float32, np int, out *float32)
// out[u] = Σ q[i]*kt[i*np+u] for i < 32, u < np, np a multiple of 16.
TEXT ·scoresT(SB), NOSPLIT, $0-32
	MOVQ q+0(FP), SI
	MOVQ kt+8(FP), BX
	MOVQ np+16(FP), DX
	MOVQ out+24(FP), DI
	MOVQ DX, R8
	SHLQ $2, R8 // a row of kt in bytes
	TESTQ DX, DX
	JEQ  tdone
tblock:
	XORPS X0, X0
	XORPS X1, X1
	XORPS X2, X2
	XORPS X3, X3
	MOVQ SI, R9
	MOVQ BX, R10
	MOVQ $32, CX
trow:
	MOVSS  (R9), X4
	SHUFPS $0, X4, X4
	MOVUPS (R10), X5
	MOVUPS 16(R10), X6
	MOVUPS 32(R10), X7
	MOVUPS 48(R10), X8
	MULPS  X4, X5
	MULPS  X4, X6
	MULPS  X4, X7
	MULPS  X4, X8
	ADDPS  X5, X0
	ADDPS  X6, X1
	ADDPS  X7, X2
	ADDPS  X8, X3
	ADDQ   $4, R9
	ADDQ   R8, R10
	DECQ   CX
	JNE    trow
	MOVUPS X0, (DI)
	MOVUPS X1, 16(DI)
	MOVUPS X2, 32(DI)
	MOVUPS X3, 48(DI)
	ADDQ $64, DI
	ADDQ $64, BX
	SUBQ $16, DX
	JNE  tblock
tdone:
	RET
