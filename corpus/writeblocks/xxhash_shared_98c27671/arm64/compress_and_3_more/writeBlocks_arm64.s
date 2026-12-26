// Written for this port (cespare/xxhash and klauspost/compress are MIT licensed).

#include "textflag.h"

// The round of XXH64 is v = rol(v + lane*prime2, 31) * prime1. The loop keeps
// x = v / prime1, the value before the last multiplication, so that this
// multiplication and the addition of the next lane become one MADD:
//
//	x = ror(x*prime1 + lane*prime2, 33)
//
// This leaves MADD and ROR on the dependency chain of an accumulator: 4 cycles
// per 32 bytes, which is also what two multiplications per cycle allow.
#define ROUND(x, lane) \
	MADD R7, lane, x, x \
	ROR  $33, x, x

// func writeBlocks(s *Digest, b []byte) int
//
// Not NOSPLIT, as in the official code: the stack check is the preemption point
// that lets a stop-the-world proceed between chunks. The frame must be at least
// abi.StackSmall (128), or the assembler marks this leaf NOSPLIT anyway.
TEXT ·writeBlocks(SB), $128-40
	MOVD s+0(FP), R0
	MOVD b_base+8(FP), R1
	MOVD b_len+16(FP), R2
	MOVD $0x9E3779B185EBCA87, R7
	MOVD $0xC2B2AE3D27D4EB4F, R8
	LDP  (R0), (R3, R4)
	LDP  16(R0), (R5, R6)
	AND  $~31, R2, R2
	MOVD R2, ret+32(FP)

	// The first block has v itself instead of x.
	LDP.P 32(R1), (R9, R10)
	LDP   -16(R1), (R11, R12)
	SUBS  $32, R2, R2
	MADD  R8, R3, R9, R3
	MADD  R8, R4, R10, R4
	MADD  R8, R5, R11, R5
	MADD  R8, R6, R12, R6
	ROR   $33, R3, R3
	ROR   $33, R4, R4
	ROR   $33, R5, R5
	ROR   $33, R6, R6
	BEQ   done

	PCALIGN $32
loop:
	LDP.P 32(R1), (R9, R10)
	LDP   -16(R1), (R11, R12)
	MUL   R8, R9, R9
	MUL   R8, R10, R10
	MUL   R8, R11, R11
	MUL   R8, R12, R12
	SUBS  $32, R2, R2
	ROUND(R3, R9)
	ROUND(R4, R10)
	ROUND(R5, R11)
	ROUND(R6, R12)
	BNE   loop

done:
	MUL R7, R3, R3
	MUL R7, R4, R4
	MUL R7, R5, R5
	MUL R7, R6, R6
	STP (R3, R4), (R0)
	STP (R5, R6), 16(R0)
	RET
