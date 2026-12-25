#include "textflag.h"

// v0-v3 are in R3-R6.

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

// func finalize(d *digest) uint64
TEXT ·finalize(SB), NOSPLIT, $0-16
	MOVD d+0(FP), R0
	LDP  (R0), (R3, R4)
	LDP  16(R0), (R5, R6)
	MOVD 48(R0), R7
	EOR  R7, R6, R6
	ROUND
	ROUND
	EOR  R7, R3, R3
	EOR  $0xff, R5, R5
	ROUND
	ROUND
	ROUND
	LAST
	MOVD R3, ret+8(FP)
	RET
