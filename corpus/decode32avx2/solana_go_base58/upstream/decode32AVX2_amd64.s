//go:build amd64 && !purego

#include "textflag.h"

// C2D: char -> digit in place; bad |= 0xFF where invalid.
// Y13/Y14 = nibble tables, Y15 = 0x0F, Y12 = 0.
#define C2D(v, t1, t2, bad) \
	VPAND Y15, v, t1;             VPSHUFB t1, Y13, t1; \
	VPSRLW $4, v, t2;             VPAND Y15, t2, t2;   VPSHUFB t2, Y14, t2; \
	VPAND t2, t1, t1;             VPCMPEQB Y12, t1, t1; VPOR t1, bad, bad; \
	VPCMPGTB ·avxB64(SB), v, t1;  VPAND ·avxBm7(SB), t1, t1; \
	VPCMPGTB ·avxB96(SB), v, t2;  VPAND ·avxBm6(SB), t2, t2; VPADDB t2, t1, t1; \
	VPCMPGTB ·avxB73(SB), v, t2;  VPADDB t2, t1, t1; \
	VPCMPGTB ·avxB79(SB), v, t2;  VPADDB t2, t1, t1; \
	VPCMPGTB ·avxB108(SB), v, t2; VPADDB t2, t1, t1; \
	VPADDB ·avxBm49(SB), t1, t1; \
	VPADDB t1, v, v

// HORNER: 3 groups of 5 digits per lane -> limbs in dwords 0..2 of each lane.
// Y8/Y9 = gathers, Y10/Y11/Y12 = (58,1), (3364,1), 58.
#define HORNER(v, p, q) \
	VPSHUFB Y8, v, p; VPSHUFB Y9, v, q; \
	VPMADDUBSW Y10, p, p; VPMADDWD Y11, p, p; VPMULLD Y12, p, p; VPADDD q, p, p

// func decode32AVX2(s *byte, n int, dst *[32]byte) int
// Frame: 0 im dwords, 64 bin[8]u64.
TEXT ·decode32AVX2(SB), NOSPLIT, $128-32
	MOVQ s+0(FP), SI
	MOVQ n+8(FP), CX
	MOVQ dst+16(FP), DI
	MOVQ $45, R8
	SUBQ CX, R8                       // k = leading zero digits

	// chunks s[0:16], s[15-k:31-k], s[n-16:n]
	VMOVDQU (SI), X0
	LEAQ 15(SI), AX
	SUBQ R8, AX
	VINSERTI128 $1, (AX), Y0, Y0
	VBROADCASTI128 -16(SI)(CX*1), Y1

	VMOVDQU ·avxLoNib(SB), Y13
	VMOVDQU ·avxHiNib(SB), Y14
	VMOVDQU ·avxB15(SB), Y15
	VPXOR Y12, Y12, Y12
	VPXOR Y11, Y11, Y11
	C2D(Y0, Y8, Y9, Y11)
	C2D(Y1, Y8, Y9, Y11)
	VPMOVMSKB Y11, AX
	TESTL AX, AX
	JNZ invalid32

	// left-pad chunk 0 by k, drop the stale first byte of the last chunk
	MOVQ R8, X8
	VPBROADCASTB X8, X8
	VMOVDQU ·avxIota(SB), Y9
	VPSUBB Y8, Y9, Y9
	VPSHUFB Y9, Y0, Y0
	VPSRLDQ $1, Y1, Y1

	VMOVDQU ·avxP(SB), Y8
	VMOVDQU ·avxQ(SB), Y9
	VMOVDQU ·avxW1(SB), Y10
	VMOVDQU ·avxW2(SB), Y11
	VMOVDQU ·avxD58(SB), Y12
	HORNER(Y0, Y2, Y3)
	HORNER(Y1, Y4, Y5)
	VMOVDQU Y2, 0(SP)                 // im[0..2] at 0,4,8; im[3..5] at 16,20,24
	VMOVDQU Y4, 32(SP)                // im[6..8] at 32,36,40

	// Y2 = bin[0..3], Y3 = bin[4..7]
	LEAQ ·decTable32q(SB), DX
	VPXOR Y2, Y2, Y2
	VPXOR Y3, Y3, Y3
	VPBROADCASTD 0(SP), Y8
	VPMULUDQ 0(DX), Y8, Y9; VPADDQ Y9, Y2, Y2
	VPMULUDQ 32(DX), Y8, Y9; VPADDQ Y9, Y3, Y3
	VPBROADCASTD 4(SP), Y8
	VPMULUDQ 64(DX), Y8, Y9; VPADDQ Y9, Y2, Y2
	VPMULUDQ 96(DX), Y8, Y9; VPADDQ Y9, Y3, Y3
	VPBROADCASTD 8(SP), Y8
	VPMULUDQ 128(DX), Y8, Y9; VPADDQ Y9, Y2, Y2
	VPMULUDQ 160(DX), Y8, Y9; VPADDQ Y9, Y3, Y3
	VPBROADCASTD 16(SP), Y8
	VPMULUDQ 192(DX), Y8, Y9; VPADDQ Y9, Y2, Y2
	VPMULUDQ 224(DX), Y8, Y9; VPADDQ Y9, Y3, Y3
	VPBROADCASTD 20(SP), Y8
	VPMULUDQ 288(DX), Y8, Y9; VPADDQ Y9, Y3, Y3
	VPBROADCASTD 24(SP), Y8
	VPMULUDQ 352(DX), Y8, Y9; VPADDQ Y9, Y3, Y3
	VPBROADCASTD 32(SP), Y8
	VPMULUDQ 416(DX), Y8, Y9; VPADDQ Y9, Y3, Y3
	VPBROADCASTD 36(SP), Y8
	VPMULUDQ 480(DX), Y8, Y9; VPADDQ Y9, Y3, Y3
	VPBROADCASTD 40(SP), Y8
	VPMULUDQ 544(DX), Y8, Y9; VPADDQ Y9, Y3, Y3
	VMOVDQU Y2, 64(SP)
	VMOVDQU Y3, 96(SP)

	// 32-bit ADC carry chain, LSB first, byte-swapped into dst
	MOVL 120(SP), AX; BSWAPL AX; MOVL AX, 28(DI)
	CLC
	MOVL 112(SP), AX; ADCL 124(SP), AX; BSWAPL AX; MOVL AX, 24(DI)
	MOVL 104(SP), AX; ADCL 116(SP), AX; BSWAPL AX; MOVL AX, 20(DI)
	MOVL 96(SP), AX; ADCL 108(SP), AX; BSWAPL AX; MOVL AX, 16(DI)
	MOVL 88(SP), AX; ADCL 100(SP), AX; BSWAPL AX; MOVL AX, 12(DI)
	MOVL 80(SP), AX; ADCL 92(SP), AX; BSWAPL AX; MOVL AX, 8(DI)
	MOVL 72(SP), AX; ADCL 84(SP), AX; BSWAPL AX; MOVL AX, 4(DI)
	MOVL 64(SP), AX; ADCL 76(SP), AX; BSWAPL AX; MOVL AX, 0(DI)
	MOVL 68(SP), AX; ADCL $0, AX; JNZ toolarge
	XORL AX, AX
	MOVQ AX, ret+24(FP)
	VZEROUPPER
	RET
invalid32:
	MOVQ $1, ret+24(FP)
	VZEROUPPER
	RET
toolarge:
	MOVQ $2, ret+24(FP)
	VZEROUPPER
	RET
