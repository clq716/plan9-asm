// Isolated wrapper: build tags + #include of the original file only
// (no instruction changes).
//go:build arm64
#include "textflag.h"

// func rgbFromRGBA(dst, src *byte, n int)
TEXT ·rgbFromRGBA(SB), NOSPLIT, $0-24
	MOVD dst+0(FP), R0
	MOVD src+8(FP), R1
	MOVD n+16(FP), R2

rgbWide:
	CMP    $16, R2
	BLT    rgbNarrow
	VLD4.P 64(R1), [V0.B16, V1.B16, V2.B16, V3.B16]
	VST3.P [V0.B16, V1.B16, V2.B16], 48(R0)
	SUB    $16, R2
	B      rgbWide

rgbNarrow:
	CBZ    R2, rgbDone
	VLD4.P 32(R1), [V0.B8, V1.B8, V2.B8, V3.B8]
	VST3.P [V0.B8, V1.B8, V2.B8], 24(R0)

rgbDone:
	RET
