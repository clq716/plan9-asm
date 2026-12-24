#include "textflag.h"

// EXPF sets R to expf(X), lane by lane, as kernel.go's expf: k (R11) holds
// avxK's constants, eight lanes each. T1..T3 are overwritten.
#define EXPF(X, R, T1, T2, T3) \
	VMULPS 0(R11), X, T1 \
	; VADDPS 32(R11), T1, T1 \
	; VROUNDPS $1, T1, T1 \
	; VMULPS 64(R11), T1, T2 \
	; VSUBPS T2, X, T2 \
	; VMULPS 96(R11), T1, T3 \
	; VSUBPS T3, T2, T2 \
	; VMULPS 128(R11), T2, R \
	; VADDPS 160(R11), R, R \
	; VMULPS T2, R, R \
	; VADDPS 192(R11), R, R \
	; VMULPS T2, R, R \
	; VADDPS 224(R11), R, R \
	; VMULPS T2, R, R \
	; VADDPS 256(R11), R, R \
	; VMULPS T2, R, R \
	; VADDPS 288(R11), R, R \
	; VMULPS T2, T2, T3 \
	; VMULPS T3, R, R \
	; VADDPS T2, R, R \
	; VADDPS 320(R11), R, R \
	; VCVTTPS2DQ T1, T1 \
	; VPSLLD $23, T1, T1 \
	; VPADDD T1, R, R \
	; VCMPPS $1, 352(R11), X, T3 \
	; VANDNPS R, T3, R \
	; VCMPPS $14, 384(R11), X, T3 \
	; VBLENDVPS T3, 416(R11), R, R

// func geluAVX2(row, bias, smooth *float32, n int, k *[23][8]uint32)
// row[i] = gelu(row[i]+bias[i])*smooth[i] for i < n, n a multiple of 8.
TEXT ·geluAVX2(SB), NOSPLIT, $0-40
	MOVQ row+0(FP), DI
	MOVQ bias+8(FP), SI
	MOVQ smooth+16(FP), DX
	MOVQ n+24(FP), CX
	MOVQ k+32(FP), R11
	TESTQ CX, CX
	JEQ  gdone
gloop:
	VMOVUPS (DI), Y0
	VADDPS (SI), Y0, Y0         // x = row + bias
	VMULPS 480(R11), Y0, Y5     // z = x·(1/√2)
	VANDPS 704(R11), Y5, Y6     // a = |z|
	VMULPS 512(R11), Y6, Y8
	VADDPS 320(R11), Y8, Y8
	VMOVUPS 320(R11), Y9
	VDIVPS Y8, Y9, Y9           // t = 1/(1+p·a)
	VMULPS 544(R11), Y9, Y10
	VSUBPS 576(R11), Y10, Y10
	VMULPS Y9, Y10, Y10
	VADDPS 608(R11), Y10, Y10
	VMULPS Y9, Y10, Y10
	VSUBPS 640(R11), Y10, Y10
	VMULPS Y9, Y10, Y10
	VADDPS 672(R11), Y10, Y10
	VMULPS Y9, Y10, Y10         // poly·t
	VMULPS Y6, Y6, Y1
	VXORPS 448(R11), Y1, Y1     // -a·a
	EXPF(Y1, Y2, Y3, Y4, Y11)
	VMULPS Y2, Y10, Y10
	VMOVUPS 320(R11), Y12
	VSUBPS Y10, Y12, Y12        // e = 1 - poly·t·expf(-a·a)
	VXORPS Y13, Y13, Y13
	VCMPPS $1, Y13, Y5, Y13     // z < 0
	VANDPS 448(R11), Y13, Y13
	VXORPS Y13, Y12, Y12        // e = -e there
	VMULPS 32(R11), Y0, Y0      // 0.5·x
	VADDPS 320(R11), Y12, Y12   // 1 + e
	VMULPS Y12, Y0, Y0
	VMULPS (DX), Y0, Y0         // ·smooth
	VMOVUPS Y0, (DI)
	ADDQ $32, DI
	ADDQ $32, SI
	ADDQ $32, DX
	SUBQ $8, CX
	JNE  gloop
gdone:
	VZEROUPPER
	RET
