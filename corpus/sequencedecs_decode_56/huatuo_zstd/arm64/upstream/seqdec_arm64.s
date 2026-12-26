// Origin: klauspost/compress, zstd/seqdec_arm64.s (BSD-3-Clause).

// Copyright 2019+ Klaus Post. All rights reserved.
// Use of this source code is governed by a BSD-style license; see the LICENSE
// file of github.com/klauspost/compress.
//
// zstd/seqdec_arm64.s, sequenceDecs_decode_56_arm64

//go:build arm64

#include "textflag.h"

TEXT ·Decode56(SB), $40-32
	MOVD    br+8(FP), R1
	MOVD    24(R1), R2
	MOVBU   40(R1), R3
	MOVD    (R1), R20
	MOVD    32(R1), R5
	ADD     R5, R20, R20
	MOVD    ctx+16(FP), R0
	MOVD    72(R0), R6
	MOVD    80(R0), R7
	MOVD    88(R0), R8
	MOVD    (R0), R21
	MOVD    24(R0), R22
	MOVD    48(R0), R23
	MOVD    96(R0), R19
	MOVD    104(R0), R9
	MOVD    s+0(FP), R0
	MOVD    144(R0), R10
	MOVD    152(R0), R11
	MOVD    160(R0), R12
	PCALIGN $0x40

sequenceDecs_decode_56_amd64_main_loop:
	// Fill bitreader to have enough for the offset and match length.
	CMP  $0x08, R5
	BLT  sequenceDecs_decode_56_amd64_fill_byte_by_byte
	LSR  $0x03, R3, R0
	SUB  R0, R20, R20
	MOVD (R20), R2
	SUB  R0, R5, R5
	AND  $0x07, R3, R3
	JMP  sequenceDecs_decode_56_amd64_fill_end

sequenceDecs_decode_56_amd64_fill_byte_by_byte:
	CMP   $0x00, R5
	BLE   sequenceDecs_decode_56_amd64_fill_check_overread
	CMP   $0x07, R3
	BLE   sequenceDecs_decode_56_amd64_fill_end
	LSL   $0x08, R2, R2
	SUB   $0x01, R20, R20
	SUB   $0x01, R5, R5
	SUB   $0x08, R3, R3
	MOVBU (R20), R0
	ORR   R0, R2, R2
	JMP   sequenceDecs_decode_56_amd64_fill_byte_by_byte

sequenceDecs_decode_56_amd64_fill_check_overread:
	CMP $0x40, R3
	BHI error_overread

sequenceDecs_decode_56_amd64_fill_end:
	// Update offset
	MOVD R8, R0
	LSL  R3, R2, R14
	LSR  $0x01, R14, R14
	UBFX $8, R0, $8, R1
	LSR  $0x20, R0, R0
	ADD  R1, R3, R3
	EOR  $0x3f, R1, R1
	LSR  R1, R14, R14
	ADD  R14, R0, R0
	MOVD R0, 16(R9)

	// Update match length
	MOVD R7, R0
	LSL  R3, R2, R14
	LSR  $0x01, R14, R14
	UBFX $8, R0, $8, R1
	LSR  $0x20, R0, R0
	ADD  R1, R3, R3
	EOR  $0x3f, R1, R1
	LSR  R1, R14, R14
	ADD  R14, R0, R0
	MOVD R0, 8(R9)

	// Update literal length
	MOVD R6, R0
	LSL  R3, R2, R14
	LSR  $0x01, R14, R14
	UBFX $8, R0, $8, R1
	LSR  $0x20, R0, R0
	ADD  R1, R3, R3
	EOR  $0x3f, R1, R1
	LSR  R1, R14, R14
	ADD  R14, R0, R0
	MOVD R0, (R9)

	// Fill bitreader for state updates
	UBFX $8, R8, $8, R0
	CMP  $0x00, R19
	BEQ  sequenceDecs_decode_56_amd64_skip_update

	// Update Literal Length State
	MOVBU R6, R13
	LSRW  $0x10, R6, R6
	LSL   R3, R2, R14
	LSR   $0x01, R14, R14
	ADD   R13, R3, R3
	EOR   $0x3f, R13, R13
	LSR   R13, R14, R14
	ADD   R14, R6, R6

	// Load ctx.llTable
	MOVD (R21)(R6<<3), R6

	// Update Match Length State
	MOVBU R7, R13
	LSRW  $0x10, R7, R7
	LSL   R3, R2, R14
	LSR   $0x01, R14, R14
	ADD   R13, R3, R3
	EOR   $0x3f, R13, R13
	LSR   R13, R14, R14
	ADD   R14, R7, R7

	// Load ctx.mlTable
	MOVD (R22)(R7<<3), R7

	// Update Offset State
	MOVBU R8, R13
	LSRW  $0x10, R8, R8
	LSL   R3, R2, R14
	LSR   $0x01, R14, R14
	ADD   R13, R3, R3
	EOR   $0x3f, R13, R13
	LSR   R13, R14, R14
	ADD   R14, R8, R8

	// Load ctx.ofTable
	MOVD (R23)(R8<<3), R8

sequenceDecs_decode_56_amd64_skip_update:
	// Adjust offset
	MOVD 16(R9), R1
	CMP  $0x01, R0
	BLS  sequenceDecs_decode_56_amd64_adjust_offsetB_1_or_0
	MOVD R11, R12
	MOVD R10, R11
	MOVD R1, R10
	JMP  sequenceDecs_decode_56_amd64_after_adjust

sequenceDecs_decode_56_amd64_adjust_offsetB_1_or_0:
	MOVD (R9), R16
	CMP  $0x00000000, R16
	BNE  sequenceDecs_decode_56_amd64_adjust_offset_maybezero
	ADD  $1, R1, R1
	JMP  sequenceDecs_decode_56_amd64_adjust_offset_nonzero

sequenceDecs_decode_56_amd64_adjust_offset_maybezero:
	TST  R1, R1
	BNE  sequenceDecs_decode_56_amd64_adjust_offset_nonzero
	MOVD R10, R1
	JMP  sequenceDecs_decode_56_amd64_after_adjust

sequenceDecs_decode_56_amd64_adjust_offset_nonzero:
	CMP $0x01, R1
	BLO sequenceDecs_decode_56_amd64_adjust_zero
	BEQ sequenceDecs_decode_56_amd64_adjust_one
	CMP $0x02, R1
	BHI sequenceDecs_decode_56_amd64_adjust_three
	JMP sequenceDecs_decode_56_amd64_adjust_two

sequenceDecs_decode_56_amd64_adjust_zero:
	MOVD R10, R0
	JMP  sequenceDecs_decode_56_amd64_adjust_test_temp_valid

sequenceDecs_decode_56_amd64_adjust_one:
	MOVD R11, R0
	JMP  sequenceDecs_decode_56_amd64_adjust_test_temp_valid

sequenceDecs_decode_56_amd64_adjust_two:
	MOVD R12, R0
	JMP  sequenceDecs_decode_56_amd64_adjust_test_temp_valid

sequenceDecs_decode_56_amd64_adjust_three:
	SUB $1, R10, R0

sequenceDecs_decode_56_amd64_adjust_test_temp_valid:
	CMP  $0x01, R1
	CSEL NE, R11, R12, R12
	MOVD R10, R11
	MOVD R0, R10
	MOVD R0, R1

sequenceDecs_decode_56_amd64_after_adjust:
	MOVD R1, 16(R9)

	// Check values
	MOVD 8(R9), R0
	MOVD (R9), R13
	ADD  R13, R0, R14
	MOVD s+0(FP), R4
	MOVD 256(R4), R16
	ADD  R14, R16, R16
	MOVD R16, 256(R4)
	MOVD ctx+16(FP), R14
	MOVD 128(R14), R16
	SUBS R13, R16, R16
	MOVD R16, 128(R14)
	BMI  error_not_enough_literals
	CMP  $0x00020002, R0
	BHI  sequenceDecs_decode_56_amd64_error_match_len_too_big
	TST  R1, R1
	BNE  sequenceDecs_decode_56_amd64_match_len_ofs_ok
	TST  R0, R0
	BNE  sequenceDecs_decode_56_amd64_error_match_len_ofs_mismatch

sequenceDecs_decode_56_amd64_match_len_ofs_ok:
	ADD  $0x18, R9, R9
	SUBS $1, R19, R19
	BPL  sequenceDecs_decode_56_amd64_main_loop
	MOVD s+0(FP), R0
	MOVD R10, 144(R0)
	MOVD R11, 152(R0)
	MOVD R12, 160(R0)
	MOVD br+8(FP), R0
	MOVD R2, 24(R0)
	MOVB R3, 40(R0)
	MOVD R5, 32(R0)

	// Return success
	MOVD ctx+16(FP), R1
	MOVD R19, 96(R1)
	MOVD $0x00000000, R16
	MOVD R16, ret+24(FP)
	RET

	// Return with match length error
sequenceDecs_decode_56_amd64_error_match_len_ofs_mismatch:
	MOVD ctx+16(FP), R1
	MOVD R19, 96(R1)
	MOVD $0x00000001, R16
	MOVD R16, ret+24(FP)
	RET

	// Return with match too long error
sequenceDecs_decode_56_amd64_error_match_len_too_big:
	MOVD ctx+16(FP), R1
	MOVD R19, 96(R1)
	MOVD $0x00000002, R16
	MOVD R16, ret+24(FP)
	RET

	// Return with match offset too long error
	MOVD R19, R0
	MOVD ctx+16(FP), R1
	MOVD R0, 96(R1)
	MOVD $0x00000003, R16
	MOVD R16, ret+24(FP)
	RET

	// Return with not enough literals error
error_not_enough_literals:
	MOVD ctx+16(FP), R1
	MOVD R19, 96(R1)
	MOVD $0x00000004, R16
	MOVD R16, ret+24(FP)
	RET

	// Return with overread error
error_overread:
	MOVD ctx+16(FP), R1
	MOVD R19, 96(R1)
	MOVD $0x00000006, R16
	MOVD R16, ret+24(FP)
	RET

// skipped sequenceDecs_decode_bmi2 (generic twin preferred on arm64)

// skipped sequenceDecs_decode_56_bmi2 (generic twin preferred on arm64)
