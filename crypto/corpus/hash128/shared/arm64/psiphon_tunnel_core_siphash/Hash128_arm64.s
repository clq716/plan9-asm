#include "textflag.h"

// v0-v3 are in R3-R6.

DATA iv<>+0(SB)/8, $0x736f6d6570736575
DATA iv<>+8(SB)/8, $0x646f72616e646f83 // v1 is already combined with 0xee
DATA iv<>+16(SB)/8, $0x6c7967656e657261
DATA iv<>+24(SB)/8, $0x7465646279746573
GLOBL iv<>(SB), RODATA|NOPTR, $32

// ROUND is one SipRound. The rotations are separate instructions: EOR with a
// rotated operand has latency 2, which would lengthen the four-cycle chain.
#define ROUND \
	ADD R4, R3, R3  \
	ROR $51, R4, R4 \
	ADD R6, R5, R5  \
	ROR $48, R6, R6 \
	EOR R3, R4, R4  \
	EOR R5, R6, R6  \
	ROR $32, R3, R3 \
	ADD R4, R5, R5  \
	ADD R6, R3, R3  \
	ROR $47, R4, R4 \
	ROR $43, R6, R6 \
	EOR R5, R4, R4  \
	EOR R3, R6, R6  \
	ROR $32, R5, R5

// LAST is a SipRound followed by R3 = v0^v1^v2^v3. The new v0 cancels out, so
// with v1, v2, v3 as they are before the last rotations the result is
// ror(v1, 47) ^ ror(v3, 43) ^ v2 ^ ror(v2, 32).
#define LAST \
	ADD R4, R3, R3  \
	ROR $51, R4, R4 \
	ADD R6, R5, R5  \
	ROR $48, R6, R6 \
	EOR R3, R4, R4  \
	EOR R5, R6, R6  \
	ADD R4, R5, R5  \
	ROR $43, R6, R6 \
	ROR $47, R4, R4 \
	EOR R4, R6, R6  \
	EOR R5@>32, R5, R5 \
	EOR R5, R6, R3

// func Hash128(k0, k1 uint64, b []byte) (uint64, uint64)
TEXT ·Hash128(SB), NOSPLIT, $0-56
	LDP  k0+0(FP), (R9, R10)
	MOVD b_base+16(FP), R1
	MOVD b_len+24(FP), R2
	MOVD $iv<>(SB), R11
	LDP  (R11), (R3, R4)
	LDP  16(R11), (R5, R6)
	EOR  R9, R3, R3
	EOR  R10, R4, R4
	EOR  R9, R5, R5
	EOR  R10, R6, R6
	SUBS $8, R2, R12
	BLT  short

	// R8 = the last r = len%8 bytes, zero extended: the last 8 bytes shifted
	// right by 64-8r bits, in two steps because r may be 0. The second count
	// is ^(8*len) modulo 64 = 63-8r.
	MOVD (R1)(R12), R8
	MVN  R2<<3, R13
	AND  $~7, R2, R12
	LSR  $1, R8, R8
	LSR  R13, R8, R8

	PCALIGN $32
loop:
	MOVD.P 8(R1), R7
	EOR    R7, R6, R6
	ROUND
	ROUND
	EOR    R7, R3, R3
	SUBS   $8, R12, R12
	BNE    loop

final:
	// The last word R7 is the tail with the low byte of the length on top.
	// The length goes into v3 first, because the tail of a short input is late.
	LSL $56, R2, R7
	EOR R7, R6, R6
	EOR R8, R6, R6
	ORR R7, R8, R7
	ROUND
	ROUND
	EOR R7, R3, R3
	EOR $0xee, R5, R5
	ROUND
	ROUND
	ROUND
	ROUND
	EOR  R3, R4, R9
	EOR  R5, R6, R10
	EOR  R9, R10, R9
	MOVD R9, ret+40(FP)
	EOR  $0xdd, R4, R4
	ROUND
	ROUND
	ROUND
	LAST
	MOVD R3, ret1+48(FP)
	RET

short:
	TBZ   $2, R2, below4
	// 4 to 7 bytes: two words that may overlap
	SUB   $4, R2, R12
	MOVWU (R1), R8
	MOVWU (R1)(R12), R9
	LSL   $3, R12, R12
	LSL   R12, R9, R9
	ORR   R9, R8, R8
	B     final

below4:
	MOVD  ZR, R8
	CBZ   R2, final
	// 1 to 3 bytes: the first, the middle and the last one
	LSR   $1, R2, R12
	SUB   $1, R2, R13
	MOVBU (R1), R8
	MOVBU (R1)(R12), R9
	MOVBU (R1)(R13), R10
	LSL   $3, R12, R12
	LSL   $3, R13, R13
	LSL   R12, R9, R9
	LSL   R13, R10, R10
	ORR   R9, R8, R8
	ORR   R10, R8, R8
	B     final
