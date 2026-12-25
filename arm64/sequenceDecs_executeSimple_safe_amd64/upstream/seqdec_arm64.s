// Origin: klauspost/compress, zstd/seqdec_arm64.s (BSD-3-Clause).

// Copyright 2019+ Klaus Post. All rights reserved.
// Use of this source code is governed by a BSD-style license; see the LICENSE
// file of github.com/klauspost/compress.
//
// zstd/seqdec_arm64.s, sequenceDecs_executeSimple_safe_arm64

//go:build arm64

#include "textflag.h"

TEXT ·ExecuteSimple(SB), $32-9
	MOVD ctx+0(FP), R9
	MOVD 8(R9), R1
	TST  R1, R1
	BEQ  empty_seqs
	MOVD (R9), R0

	// seqsEnd = seqsBase + 24 * len(seqs) if ctx.prefetch, else seqsBase (prefetch off)
	MOVD  R0, R20
	MOVBU 128(R9), R10
	TST   R10, R10
	BEQ   prefetch_off
	ADD   R1<<1, R1, R20
	LSL   $0x03, R20, R20
	ADD   R0, R20, R20

prefetch_off:
	MOVD 24(R9), R2
	MOVD 32(R9), R3
	MOVD 80(R9), R5
	MOVD 104(R9), R6
	MOVD 120(R9), R7
	MOVD 56(R9), R8
	MOVD 64(R9), R9
	ADD  R9, R8, R8

	// seqsBase += 24 * seqIndex
	ADD R2<<1, R2, R10
	LSL $0x03, R10, R10
	ADD R10, R0, R0

	// outBase += outPosition
	ADD  R6, R3, R3
	MOVD R3, R19
	MOVD R3, R22
	SUB  R6, R22, R22
	MOVD R22, R21
	NEG  R22, R22
	ADD  R8, R22, R22

	// Prime the prefetch window
	MOVD R0, R11
	CMP  R20, R11
	BHS  prefetch_skip_0
	MOVD (R0), R10
	ADD  R10, R19, R19
	MOVD R19, R12
	MOVD 16(R0), R10
	SUB  R10, R12, R12
	CMP  R21, R12
	BHS  prefetch_in_out_0
	ADD  R22, R12, R12

prefetch_in_out_0:
	PRFM (R12), PLDL1KEEP
	PRFM 64(R12), PLDL1KEEP
	MOVD 8(R0), R10
	ADD  R10, R19, R19

prefetch_skip_0:
	ADD  $24, R0, R11
	CMP  R20, R11
	BHS  prefetch_skip_1
	MOVD 24(R0), R10
	ADD  R10, R19, R19
	MOVD R19, R12
	MOVD 40(R0), R10
	SUB  R10, R12, R12
	CMP  R21, R12
	BHS  prefetch_in_out_1
	ADD  R22, R12, R12

prefetch_in_out_1:
	PRFM (R12), PLDL1KEEP
	PRFM 64(R12), PLDL1KEEP
	MOVD 32(R0), R10
	ADD  R10, R19, R19

prefetch_skip_1:
	ADD  $48, R0, R11
	CMP  R20, R11
	BHS  prefetch_skip_2
	MOVD 48(R0), R10
	ADD  R10, R19, R19
	MOVD R19, R12
	MOVD 64(R0), R10
	SUB  R10, R12, R12
	CMP  R21, R12
	BHS  prefetch_in_out_2
	ADD  R22, R12, R12

prefetch_in_out_2:
	PRFM (R12), PLDL1KEEP
	PRFM 64(R12), PLDL1KEEP
	MOVD 56(R0), R10
	ADD  R10, R19, R19

prefetch_skip_2:
	ADD  $72, R0, R11
	CMP  R20, R11
	BHS  prefetch_skip_3
	MOVD 72(R0), R10
	ADD  R10, R19, R19
	MOVD R19, R12
	MOVD 88(R0), R10
	SUB  R10, R12, R12
	CMP  R21, R12
	BHS  prefetch_in_out_3
	ADD  R22, R12, R12

prefetch_in_out_3:
	PRFM (R12), PLDL1KEEP
	PRFM 64(R12), PLDL1KEEP
	MOVD 80(R0), R10
	ADD  R10, R19, R19

prefetch_skip_3:
	ADD  $96, R0, R11
	CMP  R20, R11
	BHS  prefetch_skip_4
	MOVD 96(R0), R10
	ADD  R10, R19, R19
	MOVD R19, R12
	MOVD 112(R0), R10
	SUB  R10, R12, R12
	CMP  R21, R12
	BHS  prefetch_in_out_4
	ADD  R22, R12, R12

prefetch_in_out_4:
	PRFM (R12), PLDL1KEEP
	PRFM 64(R12), PLDL1KEEP
	MOVD 104(R0), R10
	ADD  R10, R19, R19

prefetch_skip_4:
	ADD  $120, R0, R11
	CMP  R20, R11
	BHS  prefetch_skip_5
	MOVD 120(R0), R10
	ADD  R10, R19, R19
	MOVD R19, R12
	MOVD 136(R0), R10
	SUB  R10, R12, R12
	CMP  R21, R12
	BHS  prefetch_in_out_5
	ADD  R22, R12, R12

prefetch_in_out_5:
	PRFM (R12), PLDL1KEEP
	PRFM 64(R12), PLDL1KEEP
	MOVD 128(R0), R10
	ADD  R10, R19, R19

prefetch_skip_5:
	ADD  $144, R0, R11
	CMP  R20, R11
	BHS  prefetch_skip_6
	MOVD 144(R0), R10
	ADD  R10, R19, R19
	MOVD R19, R12
	MOVD 160(R0), R10
	SUB  R10, R12, R12
	CMP  R21, R12
	BHS  prefetch_in_out_6
	ADD  R22, R12, R12

prefetch_in_out_6:
	PRFM (R12), PLDL1KEEP
	PRFM 64(R12), PLDL1KEEP
	MOVD 152(R0), R10
	ADD  R10, R19, R19

prefetch_skip_6:
	ADD  $168, R0, R11
	CMP  R20, R11
	BHS  prefetch_skip_7
	MOVD 168(R0), R10
	ADD  R10, R19, R19
	MOVD R19, R12
	MOVD 184(R0), R10
	SUB  R10, R12, R12
	CMP  R21, R12
	BHS  prefetch_in_out_7
	ADD  R22, R12, R12

prefetch_in_out_7:
	PRFM    (R12), PLDL1KEEP
	PRFM    64(R12), PLDL1KEEP
	MOVD    176(R0), R10
	ADD     R10, R19, R19
	PCALIGN $0x40

prefetch_skip_7:
main_loop:
	ADD  $192, R0, R11
	CMP  R20, R11
	BHS  prefetch_skip_8
	MOVD 192(R0), R10
	ADD  R10, R19, R19
	MOVD R19, R12
	MOVD 208(R0), R10
	SUB  R10, R12, R12
	CMP  R21, R12
	BHS  prefetch_in_out_8
	ADD  R22, R12, R12

prefetch_in_out_8:
	PRFM (R12), PLDL1KEEP
	PRFM 64(R12), PLDL1KEEP
	MOVD 200(R0), R10
	ADD  R10, R19, R19

prefetch_skip_8:
	MOVD (R0), R10
	MOVD 16(R0), R11
	MOVD 8(R0), R12

	// Copy literals
	TST  R10, R10
	BEQ  check_offset
	MOVD R10, R13
	SUBS $0x10, R13, R13
	BLO  copy_1_small

copy_1_loop:
	FMOVQ (R5), F0
	FMOVQ F0, (R3)
	ADD   $0x10, R5, R5
	ADD   $0x10, R3, R3
	SUBS  $0x10, R13, R13
	BHS   copy_1_loop
	ADD   R13, R5, R5
	ADD   $16, R5, R5
	ADD   R13, R3, R3
	ADD   $16, R3, R3
	FMOVQ -16(R5), F0
	FMOVQ F0, -16(R3)
	JMP   copy_1_end

copy_1_small:
	CMP $0x03, R10
	BEQ copy_1_move_3
	BLO copy_1_move_1or2
	CMP $0x08, R10
	BLO copy_1_move_4through7
	JMP copy_1_move_8through16

copy_1_move_1or2:
	MOVBU (R5), R16
	BFI   $0, R16, $8, R13
	ADD   R10, R5, R15
	MOVBU -1(R15), R16
	BFI   $0, R16, $8, R14
	MOVB  R13, (R3)
	ADD   R10, R3, R15
	MOVB  R14, -1(R15)
	ADD   R10, R5, R5
	ADD   R10, R3, R3
	JMP   copy_1_end

copy_1_move_3:
	MOVHU (R5), R13
	MOVBU 2(R5), R16
	BFI   $0, R16, $8, R14
	MOVH  R13, (R3)
	MOVB  R14, 2(R3)
	ADD   R10, R5, R5
	ADD   R10, R3, R3
	JMP   copy_1_end

copy_1_move_4through7:
	MOVWU (R5), R13
	ADD   R10, R5, R15
	MOVWU -4(R15), R14
	MOVW  R13, (R3)
	ADD   R10, R3, R15
	MOVW  R14, -4(R15)
	ADD   R10, R5, R5
	ADD   R10, R3, R3
	JMP   copy_1_end

copy_1_move_8through16:
	MOVD (R5), R13
	ADD  R10, R5, R15
	MOVD -8(R15), R14
	MOVD R13, (R3)
	ADD  R10, R3, R15
	MOVD R14, -8(R15)
	ADD  R10, R5, R5
	ADD  R10, R3, R3

copy_1_end:
	ADD R10, R6, R6

	// Malformed input if seq.mo > t+len(hist) || seq.mo > s.windowSize)
check_offset:
	ADD R9, R6, R10
	CMP R10, R11
	BGT error_match_off_too_big
	CMP R7, R11
	BGT error_match_off_too_big

	// Copy match from history
	MOVD R11, R10
	SUBS R6, R10, R10
	BLS  copy_match
	MOVD R8, R13
	SUB  R10, R13, R13
	CMP  R10, R12
	BGT  copy_all_from_history
	MOVD R12, R10
	SUBS $0x10, R10, R10
	BLO  copy_4_small

copy_4_loop:
	FMOVQ (R13), F0
	FMOVQ F0, (R3)
	ADD   $0x10, R13, R13
	ADD   $0x10, R3, R3
	SUBS  $0x10, R10, R10
	BHS   copy_4_loop
	ADD   R10, R13, R13
	ADD   $16, R13, R13
	ADD   R10, R3, R3
	ADD   $16, R3, R3
	FMOVQ -16(R13), F0
	FMOVQ F0, -16(R3)
	JMP   copy_4_end

copy_4_small:
	CMP $0x03, R12
	BEQ copy_4_move_3
	CMP $0x08, R12
	BLO copy_4_move_4through7
	JMP copy_4_move_8through16

copy_4_move_3:
	MOVHU (R13), R10
	MOVBU 2(R13), R16
	BFI   $0, R16, $8, R11
	MOVH  R10, (R3)
	MOVB  R11, 2(R3)
	ADD   R12, R13, R13
	ADD   R12, R3, R3
	JMP   copy_4_end

copy_4_move_4through7:
	MOVWU (R13), R10
	ADD   R12, R13, R15
	MOVWU -4(R15), R11
	MOVW  R10, (R3)
	ADD   R12, R3, R15
	MOVW  R11, -4(R15)
	ADD   R12, R13, R13
	ADD   R12, R3, R3
	JMP   copy_4_end

copy_4_move_8through16:
	MOVD (R13), R10
	ADD  R12, R13, R15
	MOVD -8(R15), R11
	MOVD R10, (R3)
	ADD  R12, R3, R15
	MOVD R11, -8(R15)
	ADD  R12, R13, R13
	ADD  R12, R3, R3

copy_4_end:
	ADD R12, R6, R6
	ADD $0x18, R0, R0
	ADD $1, R2, R2
	CMP R1, R2
	BLO main_loop
	JMP loop_finished

copy_all_from_history:
	MOVD R10, R14
	SUBS $0x10, R14, R14
	BLO  copy_5_small

copy_5_loop:
	FMOVQ (R13), F0
	FMOVQ F0, (R3)
	ADD   $0x10, R13, R13
	ADD   $0x10, R3, R3
	SUBS  $0x10, R14, R14
	BHS   copy_5_loop
	ADD   R14, R13, R13
	ADD   $16, R13, R13
	ADD   R14, R3, R3
	ADD   $16, R3, R3
	FMOVQ -16(R13), F0
	FMOVQ F0, -16(R3)
	JMP   copy_5_end

copy_5_small:
	CMP $0x03, R10
	BEQ copy_5_move_3
	BLO copy_5_move_1or2
	CMP $0x08, R10
	BLO copy_5_move_4through7
	JMP copy_5_move_8through16

copy_5_move_1or2:
	MOVBU (R13), R16
	BFI   $0, R16, $8, R14
	ADD   R10, R13, R15
	MOVBU -1(R15), R16
	BFI   $0, R16, $8, R4
	MOVB  R14, (R3)
	ADD   R10, R3, R15
	MOVB  R4, -1(R15)
	ADD   R10, R13, R13
	ADD   R10, R3, R3
	JMP   copy_5_end

copy_5_move_3:
	MOVHU (R13), R14
	MOVBU 2(R13), R16
	BFI   $0, R16, $8, R4
	MOVH  R14, (R3)
	MOVB  R4, 2(R3)
	ADD   R10, R13, R13
	ADD   R10, R3, R3
	JMP   copy_5_end

copy_5_move_4through7:
	MOVWU (R13), R14
	ADD   R10, R13, R15
	MOVWU -4(R15), R4
	MOVW  R14, (R3)
	ADD   R10, R3, R15
	MOVW  R4, -4(R15)
	ADD   R10, R13, R13
	ADD   R10, R3, R3
	JMP   copy_5_end

copy_5_move_8through16:
	MOVD (R13), R14
	ADD  R10, R13, R15
	MOVD -8(R15), R4
	MOVD R14, (R3)
	ADD  R10, R3, R15
	MOVD R4, -8(R15)
	ADD  R10, R13, R13
	ADD  R10, R3, R3

copy_5_end:
	ADD R10, R6, R6
	SUB R10, R12, R12

	// Copy match from the current buffer
copy_match:
	MOVD R3, R10
	SUB  R11, R10, R10

	// ml <= mo
	CMP R11, R12
	BHI copy_overlapping_match

	// Copy non-overlapping match
	ADD  R12, R6, R6
	MOVD R12, R11
	SUBS $0x10, R11, R11
	BLO  copy_2_small

copy_2_loop:
	FMOVQ (R10), F0
	FMOVQ F0, (R3)
	ADD   $0x10, R10, R10
	ADD   $0x10, R3, R3
	SUBS  $0x10, R11, R11
	BHS   copy_2_loop
	ADD   R11, R10, R10
	ADD   $16, R10, R10
	ADD   R11, R3, R3
	ADD   $16, R3, R3
	FMOVQ -16(R10), F0
	FMOVQ F0, -16(R3)
	JMP   copy_2_end

copy_2_small:
	CMP $0x03, R12
	BEQ copy_2_move_3
	BLO copy_2_move_1or2
	CMP $0x08, R12
	BLO copy_2_move_4through7
	JMP copy_2_move_8through16

copy_2_move_1or2:
	MOVBU (R10), R16
	BFI   $0, R16, $8, R11
	ADD   R12, R10, R15
	MOVBU -1(R15), R16
	BFI   $0, R16, $8, R13
	MOVB  R11, (R3)
	ADD   R12, R3, R15
	MOVB  R13, -1(R15)
	ADD   R12, R10, R10
	ADD   R12, R3, R3
	JMP   copy_2_end

copy_2_move_3:
	MOVHU (R10), R11
	MOVBU 2(R10), R16
	BFI   $0, R16, $8, R13
	MOVH  R11, (R3)
	MOVB  R13, 2(R3)
	ADD   R12, R10, R10
	ADD   R12, R3, R3
	JMP   copy_2_end

copy_2_move_4through7:
	MOVWU (R10), R11
	ADD   R12, R10, R15
	MOVWU -4(R15), R13
	MOVW  R11, (R3)
	ADD   R12, R3, R15
	MOVW  R13, -4(R15)
	ADD   R12, R10, R10
	ADD   R12, R3, R3
	JMP   copy_2_end

copy_2_move_8through16:
	MOVD (R10), R11
	ADD  R12, R10, R15
	MOVD -8(R15), R13
	MOVD R11, (R3)
	ADD  R12, R3, R15
	MOVD R13, -8(R15)
	ADD  R12, R10, R10
	ADD  R12, R3, R3

copy_2_end:
	JMP handle_loop

	// Copy overlapping match
copy_overlapping_match:
	ADD R12, R6, R6
	CMP $0x10, R11
	BLO copy_slow_3

copy_3_blocks:
	FMOVQ (R10), F0
	FMOVQ F0, (R3)
	ADD   $0x10, R10, R10
	ADD   $0x10, R3, R3
	SUB   $0x10, R12, R12
	CMP   $0x10, R12
	BHS   copy_3_blocks
	TST   R12, R12
	BEQ   handle_loop

copy_slow_3:
	MOVBU (R10), R11
	MOVB  R11, (R3)
	ADD   $1, R10, R10
	ADD   $1, R3, R3
	SUBS  $1, R12, R12
	BNE   copy_slow_3

handle_loop:
	ADD $0x18, R0, R0
	ADD $1, R2, R2
	CMP R1, R2
	BLO main_loop

loop_finished:
	// Return value
	MOVD $0x01, R16
	MOVB R16, ret+8(FP)

	// Update the context
	MOVD ctx+0(FP), R0
	MOVD R2, 24(R0)
	MOVD R6, 104(R0)
	MOVD 80(R0), R16
	SUB  R16, R5, R5
	MOVD R5, 112(R0)
	RET

error_match_off_too_big:
	// Return value
	MOVD $0x00, R16
	MOVB R16, ret+8(FP)

	// Update the context
	MOVD ctx+0(FP), R0
	MOVD R2, 24(R0)
	MOVD R6, 104(R0)
	MOVD 80(R0), R16
	SUB  R16, R5, R5
	MOVD R5, 112(R0)
	RET

empty_seqs:
	// Return value
	MOVD $0x01, R16
	MOVB R16, ret+8(FP)
	RET
