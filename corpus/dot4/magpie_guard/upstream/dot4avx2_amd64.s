#include "textflag.h"

// The kernels below need AVX2 (kernel_amd64.go checks for it). Each does
// what the one above it, or the Go in kernel.go, does: the int8 sums
// exactly, the float32 ones lane by lane with the same operations in the
// same order and no fused multiply-add, so the same bits.

// func dot4avx2(a, b *int8, k int, out *[4]int32)
// out[j] = Σ a[i]*b[j*k+i] for i < k, k a multiple of 32.
TEXT ·dot4avx2(SB), NOSPLIT, $0-32
	MOVQ a+0(FP), BX
	MOVQ b+8(FP), SI
	MOVQ k+16(FP), DX
	MOVQ out+24(FP), DI
	LEAQ (SI)(DX*1), R8
	LEAQ (R8)(DX*1), R9
	LEAQ (R9)(DX*1), R10
	VPXOR Y8, Y8, Y8
	VPXOR Y9, Y9, Y9
	VPXOR Y10, Y10, Y10
	VPXOR Y11, Y11, Y11
	XORQ CX, CX
	TESTQ DX, DX
	JEQ  vdone
vloop:
	VPMOVSXBW (BX)(CX*1), Y0
	VPMOVSXBW 16(BX)(CX*1), Y1
	VPMOVSXBW (SI)(CX*1), Y2
	VPMOVSXBW 16(SI)(CX*1), Y3
	VPMADDWD Y0, Y2, Y2
	VPMADDWD Y1, Y3, Y3
	VPADDD Y2, Y8, Y8
	VPADDD Y3, Y8, Y8
	VPMOVSXBW (R8)(CX*1), Y4
	VPMOVSXBW 16(R8)(CX*1), Y5
	VPMADDWD Y0, Y4, Y4
	VPMADDWD Y1, Y5, Y5
	VPADDD Y4, Y9, Y9
	VPADDD Y5, Y9, Y9
	VPMOVSXBW (R9)(CX*1), Y2
	VPMOVSXBW 16(R9)(CX*1), Y3
	VPMADDWD Y0, Y2, Y2
	VPMADDWD Y1, Y3, Y3
	VPADDD Y2, Y10, Y10
	VPADDD Y3, Y10, Y10
	VPMOVSXBW (R10)(CX*1), Y4
	VPMOVSXBW 16(R10)(CX*1), Y5
	VPMADDWD Y0, Y4, Y4
	VPMADDWD Y1, Y5, Y5
	VPADDD Y4, Y11, Y11
	VPADDD Y5, Y11, Y11
	ADDQ $32, CX
	CMPQ CX, DX
	JLT  vloop
vdone:
	VEXTRACTI128 $1, Y8, X0
	VPADDD X0, X8, X8
	VPSHUFD $0x4e, X8, X0
	VPADDD X0, X8, X8
	VPSHUFD $0xb1, X8, X0
	VPADDD X0, X8, X8
	VMOVD X8, 0(DI)
	VEXTRACTI128 $1, Y9, X0
	VPADDD X0, X9, X9
	VPSHUFD $0x4e, X9, X0
	VPADDD X0, X9, X9
	VPSHUFD $0xb1, X9, X0
	VPADDD X0, X9, X9
	VMOVD X9, 4(DI)
	VEXTRACTI128 $1, Y10, X0
	VPADDD X0, X10, X10
	VPSHUFD $0x4e, X10, X0
	VPADDD X0, X10, X10
	VPSHUFD $0xb1, X10, X0
	VPADDD X0, X10, X10
	VMOVD X10, 8(DI)
	VEXTRACTI128 $1, Y11, X0
	VPADDD X0, X11, X11
	VPSHUFD $0x4e, X11, X0
	VPADDD X0, X11, X11
	VPSHUFD $0xb1, X11, X0
	VPADDD X0, X11, X11
	VMOVD X11, 12(DI)
	VZEROUPPER
	RET
