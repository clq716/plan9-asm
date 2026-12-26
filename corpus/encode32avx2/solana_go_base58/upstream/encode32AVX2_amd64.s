//go:build amd64 && !purego

#include "textflag.h"

// AVX2 base58 kernels after Firedancer's fd_base58_avx.h. Matmul rows are
// unrolled per the tables' non-zero columns. R9 = 2^93/58^5, R10 = 58^5.

// REDUCE: BX = BX mod 58^5, DX = BX / 58^5. Clobbers AX.
#define REDUCE \
	MOVQ BX, AX; MULQ R9; SHRQ $29, DX; \
	MOVQ DX, AX; IMULQ R10, AX; SUBQ AX, BX

// STEP: BX = off(SP) + carry, reduced.
#define STEP(off) \
	MOVQ off(SP), BX; ADDQ DX, BX; REDUCE

// I2R: 4 limbs < 58^5 in the qwords of in -> 20 digits, 10 per lane, MSD
// first. Y4 = spread, Y5 = 2^37/58, Y6 = 2^42/58^2, Y7 = 58. out may be in.
#define I2R(in, out) \
	VPMULUDQ Y5, in, Y8;   VPSRLQ $37, Y8, Y8; \
	VPMULUDQ Y7, Y8, Y9;   VPSUBQ Y9, in, Y9; \
	VPSRLQ $2, in, Y10;    VPMULUDQ Y6, Y10, Y10; VPSRLQ $40, Y10, Y10; \
	VPMULUDQ Y7, Y10, Y11; VPSUBQ Y11, Y8, Y11; \
	VPSRLQ $2, Y8, Y12;    VPMULUDQ Y6, Y12, Y12; VPSRLQ $40, Y12, Y12; \
	VPMULUDQ Y7, Y12, Y13; VPSUBQ Y13, Y10, Y13; \
	VPSRLQ $2, Y10, Y14;   VPMULUDQ Y6, Y14, Y14; VPSRLQ $40, Y14, Y14; \
	VPMULUDQ Y7, Y14, Y8;  VPSUBQ Y8, Y12, Y8; \
	VPSHUFB Y4, Y14, out; \
	VPSHUFB Y4, Y8, Y8;    VPSLLDQ $1, Y8, Y8;   VPOR Y8, out, out; \
	VPSHUFB Y4, Y13, Y13;  VPSLLDQ $2, Y13, Y13; VPOR Y13, out, out; \
	VPSHUFB Y4, Y11, Y11;  VPSLLDQ $3, Y11, Y11; VPOR Y11, out, out; \
	VPSHUFB Y4, Y9, Y9;    VPSLLDQ $4, Y9, Y9;   VPOR Y9, out, out

// R2B: digit -> char in place: '1' + x + 7[x>8] + [x>16] + [x>21] + 6[x>32] + [x>43].
#define R2B(v, t1, t2) \
	VPCMPGTB ·avxB8(SB), v, t1;  VPAND ·avxBm7(SB), t1, t1; \
	VPCMPGTB ·avxB32(SB), v, t2; VPAND ·avxBm6(SB), t2, t2; VPADDB t2, t1, t1; \
	VPCMPGTB ·avxB16(SB), v, t2; VPADDB t2, t1, t1; \
	VPCMPGTB ·avxB21(SB), v, t2; VPADDB t2, t1, t1; \
	VPCMPGTB ·avxB43(SB), v, t2; VPADDB t2, t1, t1; \
	VPADDB ·avxBm49(SB), t1, t1; \
	VPSUBB t1, v, v

// func encode32AVX2(src *[32]byte, dst *[48]byte) int
// Frame: 0 bin[8]u32, 32 im[12]u64.
TEXT ·encode32AVX2(SB), NOSPLIT, $128-24
	MOVQ src+0(FP), SI
	MOVQ dst+8(FP), DI
	VMOVDQU (SI), Y0
	VPXOR Y15, Y15, Y15
	VPCMPEQB Y15, Y0, Y1
	VPMOVMSKB Y1, AX
	NOTL AX
	BTSQ $32, AX
	BSFQ AX, R8                       // leading zero bytes (32 if none)
	VPSHUFB ·avxBswap(SB), Y0, Y0
	VMOVDQU Y0, 0(SP)

	// Y2 = im[1..4], Y3 = im[5..8]
	LEAQ ·encTable32q(SB), DX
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
	VPBROADCASTD 12(SP), Y8
	VPMULUDQ 192(DX), Y8, Y9; VPADDQ Y9, Y2, Y2
	VPMULUDQ 224(DX), Y8, Y9; VPADDQ Y9, Y3, Y3
	VPBROADCASTD 16(SP), Y8
	VPMULUDQ 288(DX), Y8, Y9; VPADDQ Y9, Y3, Y3
	VPBROADCASTD 20(SP), Y8
	VPMULUDQ 352(DX), Y8, Y9; VPADDQ Y9, Y3, Y3
	VPBROADCASTD 24(SP), Y8
	VPMULUDQ 416(DX), Y8, Y9; VPADDQ Y9, Y3, Y3
	VPBROADCASTD 28(SP), Y8
	VPMULUDQ 480(DX), Y8, Y9; VPADDQ Y9, Y3, Y3
	VMOVDQU Y2, 40(SP)
	VMOVDQU Y3, 72(SP)

	// Carry chains 8..5 and 4..1 run independently; the carry out of 5 is
	// then folded into 4 and 3 (further ripple: ~1e-8, see ripple32). Limbs
	// pack into Y0 = im[0..3], Y1 = im[4..7], Y2 = im[8].
	MOVQ $0xD1658F5A3402D56A, R9
	MOVQ $656356768, R10
	MOVQ 96(SP), BX
	REDUCE
	MOVQ BX, X2
	STEP(88)
	VPINSRQ $1, BX, X10, X10
	STEP(80)
	VPINSRQ $0, BX, X10, X10
	STEP(72)
	VPINSRQ $1, BX, X11, X11
	MOVQ DX, R11                      // carry into limb 4
	MOVQ 64(SP), BX
	REDUCE
	MOVQ BX, R12                      // limb 4 (unpatched)
	STEP(56)
	MOVQ BX, R13                      // limb 3 (unpatched)
	STEP(48)
	VPINSRQ $0, BX, X12, X12
	STEP(40)
	VPINSRQ $1, BX, X13, X13
	VPINSRQ $0, DX, X13, X13
	ADDQ R11, R12
	MOVQ R12, BX
	REDUCE
	VPINSRQ $0, BX, X11, X11
	VINSERTI128 $1, X10, Y11, Y1
	ADDQ DX, R13
	MOVQ R13, BX
	REDUCE
	VPINSRQ $1, BX, X12, X12
	VINSERTI128 $1, X12, Y13, Y0
	TESTQ DX, DX
	JNZ ripple32
digits32:

	VMOVDQU ·avxSpread(SB), Y4
	VMOVDQU ·avxDivA(SB), Y5
	VMOVDQU ·avxDivB(SB), Y6
	VMOVDQU ·avxD58(SB), Y7
	I2R(Y0, Y0)
	I2R(Y1, Y1)
	I2R(Y2, Y2)

	// ten_per_slot_down_32
	VEXTRACTI128 $1, Y0, X8           // hi0
	VEXTRACTI128 $1, Y1, X9           // hi1
	VPSLLDQ $10, X8, X10
	VPOR X10, X0, X3                  // o0 = lo0 | hi0<<10
	VPSRLDQ $6, X8, X10
	VPSLLDQ $4, X1, X11
	VPOR X11, X10, X10
	VPSLLDQ $14, X9, X11
	VPOR X11, X10, X10                // o1 = hi0>>6 | lo1<<4 | hi1<<14
	VINSERTI128 $1, X10, Y3, Y3       // Y3 = digits 0..31
	VPSRLDQ $2, X9, X10
	VPSLLDQ $8, X2, X11
	VPOR X11, X10, X4                 // Y4 = digits 32..44 (o2 = hi1>>2 | lo2<<8)

	// skip = leading zero digits - leading zero bytes
	VPCMPEQB Y15, Y3, Y8
	VPMOVMSKB Y8, AX
	VPCMPEQB Y15, Y4, Y8
	VPMOVMSKB Y8, CX
	ANDL $0x1FFF, CX
	SHLQ $32, CX
	ORQ CX, AX
	NOTQ AX
	BTSQ $45, AX
	BSFQ AX, CX
	SUBQ R8, CX

	R2B(Y3, Y8, Y9)
	R2B(Y4, Y8, Y9)
	VMOVDQU Y3, 0(SP)
	VMOVDQU X4, 32(SP)
	VMOVDQU (SP)(CX*1), Y8
	VMOVDQU Y8, (DI)
	VMOVDQU 16(SP)(CX*1), Y8
	VMOVDQU Y8, 16(DI)
	MOVQ $45, AX
	SUBQ CX, AX
	MOVQ AX, ret+16(FP)
	VZEROUPPER
	RET
ripple32:
	VMOVDQU Y0, 32(SP)
	MOVQ $2, CX
ripple32loop:
	MOVQ 32(SP)(CX*8), BX
	ADDQ DX, BX
	XORL DX, DX
	CMPQ BX, R10
	JCS ripple32store
	SUBQ R10, BX
	MOVQ $1, DX
ripple32store:
	MOVQ BX, 32(SP)(CX*8)
	DECQ CX
	JNS ripple32loop
	VMOVDQU 32(SP), Y0
	JMP digits32
