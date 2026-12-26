// From github.com/vllm-project/semantic-router, Apache-2.0, see its LICENSE file.
//
// src/semantic-router/pkg/embedding/vecmath/vecmath_arm64.s, dotNEON

//go:build arm64 && !purego

#include "textflag.h"

// func Dot(a, b []float32) float32
TEXT ·Dot(SB), NOSPLIT, $0-52
	MOVD a_base+0(FP), R0
	MOVD a_len+8(FP), R2
	MOVD b_base+24(FP), R1
	VEOR V0.B16, V0.B16, V0.B16
	VEOR V1.B16, V1.B16, V1.B16
	VEOR V2.B16, V2.B16, V2.B16
	VEOR V3.B16, V3.B16, V3.B16
	VEOR V4.B16, V4.B16, V4.B16
	VEOR V5.B16, V5.B16, V5.B16
	VEOR V6.B16, V6.B16, V6.B16
	VEOR V7.B16, V7.B16, V7.B16
	CMP  $32, R2
	BLT  dot_by4

dot_by32:
	VLD1.P 64(R0), [V16.S4, V17.S4, V18.S4, V19.S4]
	VLD1.P 64(R0), [V20.S4, V21.S4, V22.S4, V23.S4]
	VLD1.P 64(R1), [V24.S4, V25.S4, V26.S4, V27.S4]
	VLD1.P 64(R1), [V28.S4, V29.S4, V30.S4, V31.S4]
	VFMLA  V24.S4, V16.S4, V0.S4
	VFMLA  V25.S4, V17.S4, V1.S4
	VFMLA  V26.S4, V18.S4, V2.S4
	VFMLA  V27.S4, V19.S4, V3.S4
	VFMLA  V28.S4, V20.S4, V4.S4
	VFMLA  V29.S4, V21.S4, V5.S4
	VFMLA  V30.S4, V22.S4, V6.S4
	VFMLA  V31.S4, V23.S4, V7.S4
	SUB    $32, R2
	CMP    $32, R2
	BGE    dot_by32

dot_by4:
	CMP    $4, R2
	BLT    dot_reduce
	VLD1.P 16(R0), [V16.S4]
	VLD1.P 16(R1), [V24.S4]
	VFMLA  V24.S4, V16.S4, V0.S4
	SUB    $4, R2
	B      dot_by4

dot_reduce:
	FMOVS $(1.0), F31
	VDUP  V31.S[0], V31.S4
	VFMLA V31.S4, V1.S4, V0.S4
	VFMLA V31.S4, V3.S4, V2.S4
	VFMLA V31.S4, V5.S4, V4.S4
	VFMLA V31.S4, V7.S4, V6.S4
	VFMLA V31.S4, V2.S4, V0.S4
	VFMLA V31.S4, V6.S4, V4.S4
	VFMLA V31.S4, V4.S4, V0.S4
	VMOV  V0.S[1], V1
	VMOV  V0.S[2], V2
	VMOV  V0.S[3], V3
	FADDS F1, F0, F0
	FADDS F3, F2, F2
	FADDS F2, F0, F0

dot_by1:
	CBZ     R2, dot_done
	FMOVS.P 4(R0), F16
	FMOVS.P 4(R1), F24
	FMADDS  F24, F0, F16, F0
	SUB     $1, R2
	B       dot_by1

dot_done:
	FMOVS F0, ret+48(FP)
	RET
