#include "textflag.h"

// func DivTo(dst, x, y []float64) []float64
// Stores the result header dst[:min(len(dst), len(x), len(y))] and continues in
// the kernel, which has the same arguments and computes the same length.
TEXT ·DivTo(SB), NOSPLIT, $0-96
	LDP  dst_base+0(FP), (R0, R1)
	MOVD dst_cap+16(FP), R2
	MOVD x_len+32(FP), R3
	MOVD y_len+56(FP), R4
	CMP  R3, R1
	CSEL LT, R1, R3, R1
	CMP  R4, R1
	CSEL LT, R1, R4, R1
	STP  (R0, R1), ret_base+72(FP)
	MOVD R2, ret_cap+88(FP)
	B    ·divTo(SB)
