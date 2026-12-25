// Isolated wrapper: build tags + #include of the original file only
// (no instruction changes).
//go:build arm64
#include "textflag.h"

// func convertGray(dst *float64, src *byte, n int)
TEXT ·convertGray(SB), NOSPLIT, $0-24
	MOVD dst+0(FP), R0
	MOVD src+8(FP), R1
	MOVD n+16(FP), R2
	MOVW $257, R4

grayLoop:
	CBZ     R2, grayDone
	MOVBU.P 1(R1), R3
	MULW    R4, R3, R3
	SCVTFWD R3, F0
	VDUP    V0.D[0], V0.D2
	VORR    V0.B16, V0.B16, V1.B16
	VST1.P  [V0.D2, V1.D2], 32(R0)
	SUB     $1, R2
	B       grayLoop

grayDone:
	RET
