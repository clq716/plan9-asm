// Copyright 2025 Sun Yimin. All rights reserved.
// Use of this source code is governed by a MIT-style
// license that can be found in the LICENSE file.

//go:build amd64 && !purego

#include "textflag.h"

// Lane offsets in State4 (lane i is at offset i*32 bytes)
#define A00 (0*32)
#define A10 (1*32)
#define A20 (2*32)
#define A30 (3*32)
#define A40 (4*32)
#define A01 (5*32)
#define A11 (6*32)
#define A21 (7*32)
#define A31 (8*32)
#define A41 (9*32)
#define A02 (10*32)
#define A12 (11*32)
#define A22 (12*32)
#define A32 (13*32)
#define A42 (14*32)
#define A03 (15*32)
#define A13 (16*32)
#define A23 (17*32)
#define A33 (18*32)
#define A43 (19*32)
#define A04 (20*32)
#define A14 (21*32)
#define A24 (22*32)
#define A34 (23*32)
#define A44 (24*32)

// ROT64 rotates YMM register by n bits (64-bit lanes).
// Uses Y14 and Y15 as temporaries, result in dst.
#define ROT64(n, src, dst) \
	VPSLLQ $n, src, Y14 \
	VPSRLQ $(64-n), src, Y15 \
	VPOR Y14, Y15, dst

// THETA_RHOPI merges θ XOR and ρπ: load A[x,y], XOR D[x], rotate, store to B[dst].
// Dreg is the D[x] register (Y5-Y9), rot is the ρ offset, dst is the B output offset.
// Uses Y0 as load temp, Y1 as result, Y14/Y15 as rotate temps.
#define THETA_RHOPI(src_off, Dreg, rot, dst_off) \
	VMOVDQU src_off(AX), Y0 \
	VPXOR Dreg, Y0, Y0 \
	ROT64(rot, Y0, Y1) \
	VMOVDQU Y1, dst_off(BX)

// THETA_RHOPI_NOROT: for lane (0,0) where rotation = 0.
#define THETA_RHOPI_NOROT(src_off, Dreg, dst_off) \
	VMOVDQU src_off(AX), Y0 \
	VPXOR Dreg, Y0, Y0 \
	VMOVDQU Y0, dst_off(BX)

// func permute4AVX2(state *State4)
TEXT ·permute4AVX2(SB), $832-8
	// Frame: 800 bytes for B buffer + 32 bytes alignment padding
	MOVQ state+0(FP), AX       // AX = pointer to state
	LEAQ ·roundConstants(SB), CX // CX = pointer to round constants
	MOVQ $24, DX               // DX = round counter
	LEAQ 32(SP), BX            // BX = pointer to B buffer (on stack)

round_loop:
	// === θ step: compute column parities C[0..4] ===
	// C[0] = A[0,0] ^ A[0,1] ^ A[0,2] ^ A[0,3] ^ A[0,4]
	VMOVDQU A00(AX), Y0
	VPXOR A01(AX), Y0, Y0
	VPXOR A02(AX), Y0, Y0
	VPXOR A03(AX), Y0, Y0
	VPXOR A04(AX), Y0, Y0
	// C[1]
	VMOVDQU A10(AX), Y1
	VPXOR A11(AX), Y1, Y1
	VPXOR A12(AX), Y1, Y1
	VPXOR A13(AX), Y1, Y1
	VPXOR A14(AX), Y1, Y1
	// C[2]
	VMOVDQU A20(AX), Y2
	VPXOR A21(AX), Y2, Y2
	VPXOR A22(AX), Y2, Y2
	VPXOR A23(AX), Y2, Y2
	VPXOR A24(AX), Y2, Y2
	// C[3]
	VMOVDQU A30(AX), Y3
	VPXOR A31(AX), Y3, Y3
	VPXOR A32(AX), Y3, Y3
	VPXOR A33(AX), Y3, Y3
	VPXOR A34(AX), Y3, Y3
	// C[4]
	VMOVDQU A40(AX), Y4
	VPXOR A41(AX), Y4, Y4
	VPXOR A42(AX), Y4, Y4
	VPXOR A43(AX), Y4, Y4
	VPXOR A44(AX), Y4, Y4

	// D[x] = C[(x+4)%5] ^ ROT(C[(x+1)%5], 1)
	// D[0] = C[4] ^ ROT(C[1], 1) → Y5
	ROT64(1, Y1, Y5)
	VPXOR Y4, Y5, Y5
	// D[1] = C[0] ^ ROT(C[2], 1) → Y6
	ROT64(1, Y2, Y6)
	VPXOR Y0, Y6, Y6
	// D[2] = C[1] ^ ROT(C[3], 1) → Y7
	ROT64(1, Y3, Y7)
	VPXOR Y1, Y7, Y7
	// D[3] = C[2] ^ ROT(C[4], 1) → Y8
	ROT64(1, Y4, Y8)
	VPXOR Y2, Y8, Y8
	// D[4] = C[3] ^ ROT(C[0], 1) → Y9
	ROT64(1, Y0, Y9)
	VPXOR Y3, Y9, Y9

	// === Merged θ XOR + ρ + π ===
	// For each lane (x,y): load A[x,y], XOR D[x], rotate ρ[x,y], store to B[π(x,y)]
	// D[0]=Y5, D[1]=Y6, D[2]=Y7, D[3]=Y8, D[4]=Y9

	// (0,0) → B[0], rot 0
	THETA_RHOPI_NOROT(A00, Y5, 0*32)
	// (1,0) → B[10], rot 1
	THETA_RHOPI(A10, Y6, 1, 10*32)
	// (2,0) → B[20], rot 62
	THETA_RHOPI(A20, Y7, 62, 20*32)
	// (3,0) → B[5], rot 28
	THETA_RHOPI(A30, Y8, 28, 5*32)
	// (4,0) → B[15], rot 27
	THETA_RHOPI(A40, Y9, 27, 15*32)
	// (0,1) → B[16], rot 36
	THETA_RHOPI(A01, Y5, 36, 16*32)
	// (1,1) → B[1], rot 44
	THETA_RHOPI(A11, Y6, 44, 1*32)
	// (2,1) → B[11], rot 6
	THETA_RHOPI(A21, Y7, 6, 11*32)
	// (3,1) → B[21], rot 55
	THETA_RHOPI(A31, Y8, 55, 21*32)
	// (4,1) → B[6], rot 20
	THETA_RHOPI(A41, Y9, 20, 6*32)
	// (0,2) → B[7], rot 3
	THETA_RHOPI(A02, Y5, 3, 7*32)
	// (1,2) → B[17], rot 10
	THETA_RHOPI(A12, Y6, 10, 17*32)
	// (2,2) → B[2], rot 43
	THETA_RHOPI(A22, Y7, 43, 2*32)
	// (3,2) → B[12], rot 25
	THETA_RHOPI(A32, Y8, 25, 12*32)
	// (4,2) → B[22], rot 39
	THETA_RHOPI(A42, Y9, 39, 22*32)
	// (0,3) → B[23], rot 41
	THETA_RHOPI(A03, Y5, 41, 23*32)
	// (1,3) → B[8], rot 45
	THETA_RHOPI(A13, Y6, 45, 8*32)
	// (2,3) → B[18], rot 15
	THETA_RHOPI(A23, Y7, 15, 18*32)
	// (3,3) → B[3], rot 21
	THETA_RHOPI(A33, Y8, 21, 3*32)
	// (4,3) → B[13], rot 8
	THETA_RHOPI(A43, Y9, 8, 13*32)
	// (0,4) → B[14], rot 18
	THETA_RHOPI(A04, Y5, 18, 14*32)
	// (1,4) → B[24], rot 2
	THETA_RHOPI(A14, Y6, 2, 24*32)
	// (2,4) → B[9], rot 61
	THETA_RHOPI(A24, Y7, 61, 9*32)
	// (3,4) → B[19], rot 56
	THETA_RHOPI(A34, Y8, 56, 19*32)
	// (4,4) → B[4], rot 14
	THETA_RHOPI(A44, Y9, 14, 4*32)

	// === χ step + ι merged ===
	// A'[x,y] = B[x,y] ^ (~B[x+1,y] & B[x+2,y])
	// ι: A'[0,0] ^= RC[round] (merged into row 0)

	// Preload round constant for ι merge
	VPBROADCASTQ (CX), Y13

	// Row 0: B[0], B[1], B[2], B[3], B[4]
	VMOVDQU (0*32)(BX), Y0   // B[0]
	VMOVDQU (1*32)(BX), Y1   // B[1]
	VMOVDQU (2*32)(BX), Y2   // B[2]
	VMOVDQU (3*32)(BX), Y3   // B[3]
	VMOVDQU (4*32)(BX), Y4   // B[4]
	// A'[0,0] = B[0] ^ (~B[1] & B[2]) ^ RC
	VPANDN Y2, Y1, Y5
	VPXOR Y0, Y5, Y5
	VPXOR Y13, Y5, Y5
	VMOVDQU Y5, A00(AX)
	// A'[1,0] = B[1] ^ (~B[2] & B[3])
	VPANDN Y3, Y2, Y5
	VPXOR Y1, Y5, Y5
	VMOVDQU Y5, A10(AX)
	// A'[2,0] = B[2] ^ (~B[3] & B[4])
	VPANDN Y4, Y3, Y5
	VPXOR Y2, Y5, Y5
	VMOVDQU Y5, A20(AX)
	// A'[3,0] = B[3] ^ (~B[4] & B[0])
	VPANDN Y0, Y4, Y5
	VPXOR Y3, Y5, Y5
	VMOVDQU Y5, A30(AX)
	// A'[4,0] = B[4] ^ (~B[0] & B[1])
	VPANDN Y1, Y0, Y5
	VPXOR Y4, Y5, Y5
	VMOVDQU Y5, A40(AX)

	// Row 1: B[5], B[6], B[7], B[8], B[9]
	VMOVDQU (5*32)(BX), Y0
	VMOVDQU (6*32)(BX), Y1
	VMOVDQU (7*32)(BX), Y2
	VMOVDQU (8*32)(BX), Y3
	VMOVDQU (9*32)(BX), Y4
	VPANDN Y2, Y1, Y5
	VPXOR Y0, Y5, Y5
	VMOVDQU Y5, A01(AX)
	VPANDN Y3, Y2, Y5
	VPXOR Y1, Y5, Y5
	VMOVDQU Y5, A11(AX)
	VPANDN Y4, Y3, Y5
	VPXOR Y2, Y5, Y5
	VMOVDQU Y5, A21(AX)
	VPANDN Y0, Y4, Y5
	VPXOR Y3, Y5, Y5
	VMOVDQU Y5, A31(AX)
	VPANDN Y1, Y0, Y5
	VPXOR Y4, Y5, Y5
	VMOVDQU Y5, A41(AX)

	// Row 2: B[10], B[11], B[12], B[13], B[14]
	VMOVDQU (10*32)(BX), Y0
	VMOVDQU (11*32)(BX), Y1
	VMOVDQU (12*32)(BX), Y2
	VMOVDQU (13*32)(BX), Y3
	VMOVDQU (14*32)(BX), Y4
	VPANDN Y2, Y1, Y5
	VPXOR Y0, Y5, Y5
	VMOVDQU Y5, A02(AX)
	VPANDN Y3, Y2, Y5
	VPXOR Y1, Y5, Y5
	VMOVDQU Y5, A12(AX)
	VPANDN Y4, Y3, Y5
	VPXOR Y2, Y5, Y5
	VMOVDQU Y5, A22(AX)
	VPANDN Y0, Y4, Y5
	VPXOR Y3, Y5, Y5
	VMOVDQU Y5, A32(AX)
	VPANDN Y1, Y0, Y5
	VPXOR Y4, Y5, Y5
	VMOVDQU Y5, A42(AX)

	// Row 3: B[15], B[16], B[17], B[18], B[19]
	VMOVDQU (15*32)(BX), Y0
	VMOVDQU (16*32)(BX), Y1
	VMOVDQU (17*32)(BX), Y2
	VMOVDQU (18*32)(BX), Y3
	VMOVDQU (19*32)(BX), Y4
	VPANDN Y2, Y1, Y5
	VPXOR Y0, Y5, Y5
	VMOVDQU Y5, A03(AX)
	VPANDN Y3, Y2, Y5
	VPXOR Y1, Y5, Y5
	VMOVDQU Y5, A13(AX)
	VPANDN Y4, Y3, Y5
	VPXOR Y2, Y5, Y5
	VMOVDQU Y5, A23(AX)
	VPANDN Y0, Y4, Y5
	VPXOR Y3, Y5, Y5
	VMOVDQU Y5, A33(AX)
	VPANDN Y1, Y0, Y5
	VPXOR Y4, Y5, Y5
	VMOVDQU Y5, A43(AX)

	// Row 4: B[20], B[21], B[22], B[23], B[24]
	VMOVDQU (20*32)(BX), Y0
	VMOVDQU (21*32)(BX), Y1
	VMOVDQU (22*32)(BX), Y2
	VMOVDQU (23*32)(BX), Y3
	VMOVDQU (24*32)(BX), Y4
	VPANDN Y2, Y1, Y5
	VPXOR Y0, Y5, Y5
	VMOVDQU Y5, A04(AX)
	VPANDN Y3, Y2, Y5
	VPXOR Y1, Y5, Y5
	VMOVDQU Y5, A14(AX)
	VPANDN Y4, Y3, Y5
	VPXOR Y2, Y5, Y5
	VMOVDQU Y5, A24(AX)
	VPANDN Y0, Y4, Y5
	VPXOR Y3, Y5, Y5
	VMOVDQU Y5, A34(AX)
	VPANDN Y1, Y0, Y5
	VPXOR Y4, Y5, Y5
	VMOVDQU Y5, A44(AX)

	// Advance round constant pointer and decrement counter
	ADDQ $8, CX
	DECQ DX
	JNZ round_loop

	VZEROUPPER
	RET
