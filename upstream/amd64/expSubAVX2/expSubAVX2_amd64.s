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

// func expSubAVX2(p *float32, n int, mx float32, k *[23][8]uint32)
// p[u] = expf(p[u]-mx) for u < n, n a multiple of 8.
TEXT ·expSubAVX2(SB), NOSPLIT, $0-32
	MOVQ p+0(FP), DI
	MOVQ n+8(FP), CX
	VBROADCASTSS mx+16(FP), Y7
	MOVQ k+24(FP), R11
	TESTQ CX, CX
	JEQ  edone
eloop:
	VMOVUPS (DI), Y0
	VSUBPS Y7, Y0, Y0
	EXPF(Y0, Y1, Y2, Y3, Y4)
	VMOVUPS Y1, (DI)
	ADDQ $32, DI
	SUBQ $8, CX
	JNE  eloop
edone:
	VZEROUPPER
	RET
