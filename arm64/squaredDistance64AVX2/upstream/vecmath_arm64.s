// From github.com/vllm-project/semantic-router, Apache-2.0, see its LICENSE file.
//
// src/semantic-router/pkg/embedding/vecmath/vecmath_arm64.s, squaredDistance64NEON

//go:build arm64 && !purego

#include "textflag.h"

// func SquaredDistance64(a, b []float64) float64
TEXT ·SquaredDistance64(SB), NOSPLIT, $0-56
	MOVD  a_base+0(FP), R0
	MOVD  a_len+8(FP), R2
	MOVD  b_base+24(FP), R1
	VEOR  V0.B16, V0.B16, V0.B16
	VEOR  V1.B16, V1.B16, V1.B16
	VEOR  V2.B16, V2.B16, V2.B16
	VEOR  V3.B16, V3.B16, V3.B16
	VEOR  V4.B16, V4.B16, V4.B16
	VEOR  V5.B16, V5.B16, V5.B16
	VEOR  V6.B16, V6.B16, V6.B16
	VEOR  V7.B16, V7.B16, V7.B16
	FMOVD $(1.0), F15
	VDUP  V15.D[0], V15.D2
	CMP   $16, R2
	BLT   dist_by2

dist_by16:
	VLD1.P 64(R0), [V16.D2, V17.D2, V18.D2, V19.D2]
	VLD1.P 64(R0), [V20.D2, V21.D2, V22.D2, V23.D2]
	VLD1.P 64(R1), [V24.D2, V25.D2, V26.D2, V27.D2]
	VLD1.P 64(R1), [V28.D2, V29.D2, V30.D2, V31.D2]
	VFMLS  V15.D2, V24.D2, V16.D2
	VFMLS  V15.D2, V25.D2, V17.D2
	VFMLS  V15.D2, V26.D2, V18.D2
	VFMLS  V15.D2, V27.D2, V19.D2
	VFMLS  V15.D2, V28.D2, V20.D2
	VFMLS  V15.D2, V29.D2, V21.D2
	VFMLS  V15.D2, V30.D2, V22.D2
	VFMLS  V15.D2, V31.D2, V23.D2
	VFMLA  V16.D2, V16.D2, V0.D2
	VFMLA  V17.D2, V17.D2, V1.D2
	VFMLA  V18.D2, V18.D2, V2.D2
	VFMLA  V19.D2, V19.D2, V3.D2
	VFMLA  V20.D2, V20.D2, V4.D2
	VFMLA  V21.D2, V21.D2, V5.D2
	VFMLA  V22.D2, V22.D2, V6.D2
	VFMLA  V23.D2, V23.D2, V7.D2
	SUB    $16, R2
	CMP    $16, R2
	BGE    dist_by16

dist_by2:
	CMP    $2, R2
	BLT    dist_reduce
	VLD1.P 16(R0), [V16.D2]
	VLD1.P 16(R1), [V24.D2]
	VFMLS  V15.D2, V24.D2, V16.D2
	VFMLA  V16.D2, V16.D2, V0.D2
	SUB    $2, R2
	B      dist_by2

dist_reduce:
	VFMLA V15.D2, V1.D2, V0.D2
	VFMLA V15.D2, V3.D2, V2.D2
	VFMLA V15.D2, V5.D2, V4.D2
	VFMLA V15.D2, V7.D2, V6.D2
	VFMLA V15.D2, V2.D2, V0.D2
	VFMLA V15.D2, V6.D2, V4.D2
	VFMLA V15.D2, V4.D2, V0.D2
	VMOV  V0.D[1], V1
	FADDD F1, F0, F0

dist_by1:
	CBZ     R2, dist_done
	FMOVD.P 8(R0), F16
	FMOVD.P 8(R1), F24
	FSUBD   F24, F16, F16
	FMADDD  F16, F0, F16, F0
	SUB     $1, R2
	B       dist_by1

dist_done:
	FMOVD F0, ret+48(FP)
	RET
