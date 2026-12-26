// Origin: intel/fastgo, compress/flate/internal/deflate/lz77_arm64.s (BSD-3-Clause).

// Copyright (c) 2024, Intel Corporation.
// SPDX-License-Identifier: BSD-3-Clause

#include "textflag.h"

// func lz77Asm32kL12V2(base *level1context, input []byte, processed int, offset int, tokens []token, maxToken int) (nOffset int, ntokens []token)
// Requires: ARM64 Level 2 (SVE) and CRC32.
TEXT ·lz77Asm32kL12V2(SB), NOSPLIT, $0-112
	MOVD	base+0(FP), R6
	MOVD	input_base+8(FP), R8
	MOVD	input_len+16(FP), R5
	MOVD	processed+32(FP), R14
	MOVD	offset+40(FP), R11
	MOVD	tokens_base+48(FP), R9
	MOVD	tokens_len+56(FP), R10
	MOVD	tokens_cap+64(FP), R24
	MOVD	maxToken+72(FP), R13

	// REVIEW: The 32K level1context entry starts from the same table and token layout
	// as the 4K entry, then carries more current-candidate work in assembly.
	// Offset+1 lit+match probing stays exact: the literal token is still
	// emitted before the second candidate's match token.
	CMP	R24, R13
	BGT	l1w15v2_finish

	SUB	R11, R14, R14
	SUB	$8, R5, R5
	MOVD	$0, R27
	MOVD	$0x7800, R25
	ADD	$8192, R6, R26
	ADD	$124, R26, R7

l1w15v2_loop:
	CMP	R5, R11
	BGE	l1w15v2_finish

	// OPT: Keep the next 8 bytes and the current/offset+1 hashes live across
	// the paired-literal miss path. This mirrors the amd64 two-offset steady
	// loop without moving the existing match writer's safety boundaries.
	MOVD	(R8)(R11), R12

	// crc32cHash(fourBytes) & ((1 << 12) - 1)
	CRC32CW	R12, R27, R15
	AND	$4095, R15, R15

	LSR	$8, R12, R21
	CRC32CW	R21, R27, R23
	AND	$4095, R23, R23

l1w15v2_loop_ready:
	MOVHU	(R6)(R15<<1), R16
	ADD	R14, R11, R17
	SUB	R16, R17, R19
	AND	$0xffff, R19, R19
	SUB	$1, R19, R20
	CMP	$32768, R20
	BHS	l1w15v2_pipe_current_miss

	SUB	R19, R11, R20
	MOVD	(R8)(R20), R21
	CMPW	R21, R12
	BNE	l1w15v2_pipe_current_miss
	EOR	R12, R21, R22
	CMP	$0, R22
	BEQ	l1w15v2_current_match8

l1w15v2_current_short_match:
	RBIT	R22, R22
	CLZ	R22, R4
	LSR	$3, R4, R4
	ADD	R8, R11, R3
	ADD	R8, R20, R2
	JMP	l1w15v2_write_short_match

l1w15v2_current_match8:
	ADD	R8, R11, R3
	ADD	R8, R20, R2
	JMP	l1w15v2_current_long_match

l1w15v2_dual_candidate:
	LSR	$8, R12, R21
	CRC32CW	R21, R27, R23
	AND	$4095, R23, R23

l1w15v2_pipe_current_miss:
	// OPT: Check the offset+1 candidate before emitting the current literal.
	// The current hash table entry must be visible to the second lookup, so
	// update it before probing hash(input[offset+1:]). The next two hashes are
	// computed here and reused after a paired literal miss instead of being
	// recomputed at the top of the next loop.
	MOVH	R17, (R6)(R15<<1)
	ADD	$1, R11, R0
	CMP	R5, R0
	BGE	l1w15v2_dual_one_literal

	LSR	$16, R12, R3
	CRC32CW	R3, R27, R3
	AND	$4095, R3, R3
	LSR	$24, R12, R4
	CRC32CW	R4, R27, R4
	AND	$4095, R4, R4
	LSR	$8, R12, R21

	MOVHU	(R6)(R23<<1), R16
	ADD	$1, R17, R0
	SUB	R16, R0, R19
	AND	$0xffff, R19, R19
	SUB	$1, R19, R22
	CMP	$32768, R22
	BHS	l1w15v2_dual_second_no_match

	ADD	$1, R11, R0
	SUB	R19, R0, R20
	MOVWU	(R8)(R20), R22
	CMPW	R22, R21
	BNE	l1w15v2_dual_second_no_match

l1w15v2_dual_lit_match:
	// OPT: offset+1 already matched four bytes. Emit the literal, then gate the
	// shifted match on byte 4 before paying for full eight-byte classification;
	// this keeps short digit matches on the cheaper path.
	AND	$0xff, R12, R22
	ORR	R25, R22, R0
	MOVW	R0, (R9)(R10<<2)
	ADD	$1, R10, R10
	MOVWU	(R7)(R22<<2), R0
	ADD	$1, R0, R0
	MOVW	R0, (R7)(R22<<2)
	ADD	$1, R11, R11
	ADD	$1, R17, R17
	CMP	R13, R10
	BGT	l1w15v2_finish
	MOVD	R23, R15
	ADD	R8, R11, R3
	ADD	R8, R20, R2
	MOVBU	4(R2), R21
	MOVBU	4(R3), R22
	CMPW	R21, R22
	BNE	l1w15v2_dual_lit_match_len4
	MOVD	(R3), R21
	MOVD	(R2), R22
	EOR	R21, R22, R21
	CMP	$0, R21
	BEQ	l1w15v2_current_long_match
	RBIT	R21, R21
	CLZ	R21, R4
	LSR	$3, R4, R4
	JMP	l1w15v2_write_short_match
l1w15v2_dual_lit_match_len4:
	MOVD	$4, R4
	JMP	l1w15v2_write_short_match

l1w15v2_dual_second_no_match:
	// OPT: Pack two consecutive literal misses into one token, matching the
	// amd64 level1context no-match fast path. The next iteration consumes the
	// precomputed offset+2/offset+3 hashes through l1w15v2_loop_ready.
	ADD	$1, R17, R0
	MOVH	R0, (R6)(R23<<1)
	AND	$0xff, R12, R22
	AND	$0xff, R21, R1
	MOVWU	(R7)(R22<<2), R0
	ADD	$1, R0, R0
	MOVW	R0, (R7)(R22<<2)
	MOVWU	(R7)(R1<<2), R0
	ADD	$1, R0, R0
	MOVW	R0, (R7)(R1<<2)
	ADD	$31, R1, R1
	LSL	$10, R1, R1
	ORR	R1, R22, R0
	MOVW	R0, (R9)(R10<<2)
	ADD	$1, R10, R10
	ADD	$2, R11, R0
	MOVD	(R8)(R0), R12
	MOVD	R0, R11
	MOVD	R3, R15
	MOVD	R4, R23
	CMP	R13, R10
	BGT	l1w15v2_finish
	CMP	R5, R11
	BGE	l1w15v2_finish
	JMP	l1w15v2_loop_ready

l1w15v2_dual_one_literal:
	AND	$0xff, R12, R22
	ORR	R25, R22, R0
	MOVW	R0, (R9)(R10<<2)
	ADD	$1, R10, R10
	MOVWU	(R7)(R22<<2), R0
	ADD	$1, R0, R0
	MOVW	R0, (R7)(R22<<2)
	ADD	$1, R11, R11
	CMP	R13, R10
	BGT	l1w15v2_finish
	JMP	l1w15v2_finish

l1w15v2_no_match:
	MOVH	R17, (R6)(R15<<1)
	AND	$0xff, R12, R22
	ORR	R25, R22, R23
	MOVW	R23, (R9)(R10<<2)
	ADD	$1, R10, R10
	MOVWU	(R7)(R22<<2), R23
	ADD	$1, R23, R23
	MOVW	R23, (R7)(R22<<2)
	ADD	$1, R11, R11
	CMP	R13, R10
	BGT	l1w15v2_finish
	JMP	l1w15v2_lit_match_probe

l1w15v2_lit_match_probe:
	// OPT: After emitting a literal, probe offset+1 before returning to the
	// loop. On a miss, reuse the just-computed hash state to emit that next
	// literal, which keeps the random/no-match path from paying for duplicate
	// work.
	CMP	R5, R11
	BGE	l1w15v2_finish

	MOVD	(R8)(R11), R12
	CRC32CW	R12, R27, R15
	AND	$4095, R15, R15

	MOVHU	(R6)(R15<<1), R16
	ADD	R14, R11, R17
	SUB	R16, R17, R19
	AND	$0xffff, R19, R19
	SUB	$1, R19, R20
	CMP	$32768, R20
	BHS	l1w15v2_dual_candidate

	SUB	R19, R11, R20
	MOVWU	(R8)(R20), R21
	CMPW	R21, R12
	BNE	l1w15v2_dual_candidate
	JMP	l1w15v2_match_candidate

l1w15v2_match_candidate:
	// REVIEW: The 32K path is the staging point for moving more of level1context LZ77
	// into assembly. Keep the 4K entry narrow, but handle the full window here
	// once the current hash candidate has already proven a match.
	ADD	R8, R11, R3
	ADD	R8, R20, R2
	MOVD	$4, R4
	MOVBU	4(R2), R21
	MOVBU	4(R3), R22
	CMPW	R21, R22
	BNE	l1w15v2_write_short_match
	MOVD	$5, R4
	MOVBU	5(R2), R21
	MOVBU	5(R3), R22
	CMPW	R21, R22
	BNE	l1w15v2_write_short_match
	MOVD	$6, R4
	MOVBU	6(R2), R21
	MOVBU	6(R3), R22
	CMPW	R21, R22
	BNE	l1w15v2_write_short_match
	MOVD	$7, R4
	MOVBU	7(R2), R21
	MOVBU	7(R3), R22
	CMPW	R21, R22
	BNE	l1w15v2_write_short_match
	MOVD	$8, R4
	MOVBU	8(R2), R21
	MOVBU	8(R3), R22
	CMPW	R21, R22
	BEQ	l1w15v2_current_long_match

l1w15v2_write_short_match:
	MOVH	R17, (R6)(R15<<1)
	MOVWU	1(R3), R12
	CRC32CW	R12, R27, R15
	AND	$4095, R15, R15
	ADD	$1, R17, R21
	MOVH	R21, (R6)(R15<<1)
	MOVWU	2(R3), R12
	CRC32CW	R12, R27, R15
	AND	$4095, R15, R15
	ADD	$2, R17, R21
	MOVH	R21, (R6)(R15<<1)

	ADD	$254, R4, R21
	// OPT: Compute getDistSymbol(dist) for the full 32K window. The short
	// ladder used by the 4K path is faster for tiny distances, but would keep
	// far current-offset matches on the Go path.
	CMP	$2, R19
	BGT	l1w15v2_dist_compute
	SUB	$1, R19, R22
	MOVD	$0, R0
	JMP	l1w15v2_dist_done
l1w15v2_dist_compute:
	SUB	$1, R19, R20
	CLZ	R20, R22
	MOVD	$64, R23
	SUB	R22, R23, R22
	SUB	$2, R22, R22
	MOVD	$1, R23
	LSL	R22, R23, R23
	SUB	$1, R23, R23
	AND	R20, R23, R0
	LSR	R22, R20, R23
	ADD	R22, R22, R12
	ADD	R12, R23, R22
l1w15v2_dist_done:
	LSL	$10, R22, R23
	ORR	R23, R21, R23
	LSL	$19, R0, R20
	ORR	R20, R23, R23
	MOVW	R23, (R9)(R10<<2)
	ADD	$1, R10, R10
	ADD	R4, R11, R11
	MOVWU	(R7)(R21<<2), R23
	ADD	$1, R23, R23
	MOVW	R23, (R7)(R21<<2)
	MOVWU	(R26)(R22<<2), R23
	ADD	$1, R23, R23
	MOVW	R23, (R26)(R22<<2)
	CMP	R13, R10
	BGT	l1w15v2_finish
	JMP	l1w15v2_loop

l1w15v2_current_long_match:
	// OPT: Continue the current-offset match in assembly. SVE skips whole
	// vector chunks that are fully equal, then scalar 8-byte compares locate
	// the exact mismatch or handle the tail. Matches up to 258 bytes use the
	// normal writer; larger matches use the repeated-token path when the safe
	// token budget can finish the whole logical match before returning to Go.
	// REVIEW: If the scalar compare would receive maxLength < 8, it returns 0;
	// keep the already-proven match at length 8 in that tail case.
	SUB	R11, R5, R0
	SUB	$8, R0, R0
	CMP	$8, R0
	BLT	l1w15v2_current_long_len8

	MOVD	R0, R12
	LSR	$3, R12, R12
	LSL	$3, R12, R12
	MOVD	$0, R4
	// REVIEW: SVE setup pays off on longer continuations. Short continuations
	// stay on the scalar 8-byte loop to avoid PTRUE/ZCNTB overhead.
	CMP	$64, R0
	BLT	l1w15v2_current_long_compare8_loop
	WORD	$0x2518e3e0	// ptrue p0.b
	WORD	$0x0420e3f4	// cntb x20
l1w15v2_current_long_sve_loop:
	SUB	R4, R0, R23
	CMP	R20, R23
	BLT	l1w15v2_current_long_compare8_loop
	ADD	R4, R2, R21
	ADD	R4, R3, R22
	ADD	$8, R21, R21
	ADD	$8, R22, R22
	WORD	$0xa400a2a0	// ld1b {z0.b}, p0/z, [x21]
	WORD	$0xa400a2c1	// ld1b {z1.b}, p0/z, [x22]
	WORD	$0x2400a031	// cmpne p1.b, p0/z, z1.b, z0.b
	WORD	$0x2550c020	// ptest p0, p1.b
	BNE	l1w15v2_current_long_compare8_loop
	ADD	R20, R4, R4
	JMP	l1w15v2_current_long_sve_loop
l1w15v2_current_long_compare8_loop:
	CMP	R12, R4
	BGE	l1w15v2_current_long_tail_loop
	ADD	R4, R2, R21
	ADD	R4, R3, R22
	MOVD	8(R21), R21
	MOVD	8(R22), R22
	EOR	R22, R21, R21
	CMP	$0, R21
	BNE	l1w15v2_current_long_mismatch8
	ADD	$8, R4, R4
	JMP	l1w15v2_current_long_compare8_loop

l1w15v2_current_long_tail_loop:
	CMP	R0, R4
	BGE	l1w15v2_current_long_compare_done
	ADD	R4, R2, R21
	ADD	R4, R3, R22
	MOVBU	8(R21), R21
	MOVBU	8(R22), R22
	CMPW	R21, R22
	BNE	l1w15v2_current_long_mismatch_tail
	ADD	$1, R4, R4
	JMP	l1w15v2_current_long_tail_loop

l1w15v2_current_long_mismatch8:
	RBIT	R21, R21
	CLZ	R21, R21
	LSR	$3, R21, R21
	ADD	R21, R4, R4
	ADD	$8, R4, R4
	JMP	l1w15v2_current_long_match_ready

l1w15v2_current_long_mismatch_tail:
	ADD	$8, R4, R4
	JMP	l1w15v2_current_long_match_ready

l1w15v2_current_long_compare_done:
	ADD	$8, R0, R4
	JMP	l1w15v2_current_long_match_ready

l1w15v2_current_long_match_ready:
	CMP	$258, R4
	BLE	l1w15v2_write_short_match
	MOVD	R4, R20
	SUB	$1, R20, R20
	MOVD	$258, R23
	UDIV	R23, R20, R20
	ADD	$1, R20, R20
	ADD	R10, R20, R20
	CMP	R13, R20
	BGT	l1w15v2_finish
	JMP	l1w15v2_write_large_match

l1w15v2_current_long_len8:
	MOVD	$8, R4
	JMP	l1w15v2_write_short_match

l1w15v2_write_large_match:
	// OPT: Emit repeated 258-byte tokens in assembly once the current-offset
	// match length is known. The hash table is updated only for the initial
	// position and the final remainder, matching the Go fallback.
	MOVH	R17, (R6)(R15<<1)
	MOVWU	1(R3), R12
	CRC32CW	R12, R27, R15
	AND	$4095, R15, R15
	ADD	$1, R17, R21
	MOVH	R21, (R6)(R15<<1)
	MOVWU	2(R3), R12
	CRC32CW	R12, R27, R15
	AND	$4095, R15, R15
	ADD	$2, R17, R21
	MOVH	R21, (R6)(R15<<1)

	MOVD	$512, R21
	CMP	$2, R19
	BGT	l1w15v2_large_dist_compute
	SUB	$1, R19, R22
	MOVD	$0, R0
	JMP	l1w15v2_large_dist_done
l1w15v2_large_dist_compute:
	SUB	$1, R19, R20
	CLZ	R20, R22
	MOVD	$64, R23
	SUB	R22, R23, R22
	SUB	$2, R22, R22
	MOVD	$1, R23
	LSL	R22, R23, R23
	SUB	$1, R23, R23
	AND	R20, R23, R0
	LSR	R22, R20, R23
	ADD	R22, R22, R12
	ADD	R12, R23, R22
l1w15v2_large_dist_done:
	LSL	$10, R22, R23
	ORR	R23, R21, R23
	LSL	$19, R0, R20
	ORR	R20, R23, R12

l1w15v2_large_repeat_loop:
	CMP	$258, R4
	BLE	l1w15v2_large_remainder
	MOVW	R12, (R9)(R10<<2)
	ADD	$1, R10, R10
	ADD	$258, R11, R11
	SUB	$258, R4, R4
	MOVWU	(R7)(R21<<2), R23
	ADD	$1, R23, R23
	MOVW	R23, (R7)(R21<<2)
	MOVWU	(R26)(R22<<2), R23
	ADD	$1, R23, R23
	MOVW	R23, (R26)(R22<<2)
	CMP	R13, R10
	BGT	l1w15v2_finish
	JMP	l1w15v2_large_repeat_loop

l1w15v2_large_remainder:
	CMP	$4, R4
	BLT	l1w15v2_large_literal_remainder
	MOVWU	(R8)(R11), R12
	CRC32CW	R12, R27, R15
	AND	$4095, R15, R15
	ADD	R14, R11, R17
	ADD	R8, R11, R3
	JMP	l1w15v2_write_short_match

l1w15v2_large_literal_remainder:
	MOVWU	(R8)(R11), R12
	AND	$0xff, R12, R22
	ORR	R25, R22, R23
	MOVW	R23, (R9)(R10<<2)
	ADD	$1, R10, R10
	MOVWU	(R7)(R22<<2), R23
	ADD	$1, R23, R23
	MOVW	R23, (R7)(R22<<2)
	ADD	$1, R11, R11
	CMP	R13, R10
	BGT	l1w15v2_finish
	JMP	l1w15v2_loop

l1w15v2_finish:
	MOVD	R11, nOffset+80(FP)
	MOVD	R9, ntokens_base+88(FP)
	MOVD	R10, ntokens_len+96(FP)
	MOVD	R24, ntokens_cap+104(FP)
	RET

// REVIEW: Generated from the level1context ARM64 shape. The level2context path
// keeps the same window-specific control flow but uses a 32K hash table and
