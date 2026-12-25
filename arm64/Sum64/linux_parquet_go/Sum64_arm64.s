// The tail for less than 32 bytes is adapted from xxhash_arm64.s of
// github.com/cespare/xxhash/v2 (MIT licence, see LICENSE).

#include "textflag.h"

DATA primes<>+0(SB)/8, $0x9E3779B185EBCA87  // prime1
DATA primes<>+8(SB)/8, $0xC2B2AE3D27D4EB4F  // prime2
DATA primes<>+16(SB)/8, $0x165667B19E3779F9 // prime3
DATA primes<>+24(SB)/8, $0x85EBCA77C2B2AE63 // prime4
DATA primes<>+32(SB)/8, $0x27D4EB2F165667C5 // prime5
DATA primes<>+40(SB)/8, $0xdef35b010f796ca9 // prime1*prime2
GLOBL primes<>(SB), RODATA|NOPTR, $48

// Registers
//   R0       h
//   R1, R2   input pointer, len(b); R14 counts the bytes in whole blocks
//   R3-R6    accumulators of the block loop
//   R7, R8, R15, R16, R17, R19  prime1-prime5 and prime1*prime2
//   R9-R12   input words

// The round of XXH64 is v = rol(v + lane*prime2, 31) * prime1. The loop keeps
// x = v / prime1, the value before the last multiplication, so that this
// multiplication and the addition of the next lane become one MADD.
#define ROUND(x, lane) \
	MADD R7, lane, x, x \
	ROR  $33, x, x

// WORD8 is h = rol(h ^ round(0, k), 27)*prime1 + prime4.
#define WORD8(k) \
	MUL  R8, k, k   \
	ROR  $33, k, k  \
	MUL  R7, k, k   \
	EOR  k, R0, R0  \
	ROR  $37, R0, R0 \
	MADD R7, R16, R0, R0

// BYTE is h = rol(h ^ k*prime5, 11)*prime1.
#define BYTE(k) \
	MUL R17, k, k   \
	EOR k, R0, R0   \
	ROR $53, R0, R0 \
	MUL R7, R0, R0

// MERGE is h = (h ^ round(0, v))*prime1 + prime4, t = v*prime2.
#define MERGE(t) \
	ROR  $33, t, t \
	MUL  R7, t, t  \
	EOR  t, R0, R0 \
	MADD R7, R16, R0, R0

// func Sum64(b []byte) uint64
TEXT ·Sum64(SB), NOSPLIT, $0-32
	MOVD b_base+0(FP), R1
	MOVD b_len+8(FP), R2
	MOVD $primes<>(SB), R13
	LDP  (R13), (R7, R8)
	LDP  16(R13), (R15, R16)
	LDP  32(R13), (R17, R19)
	SUBS $32, R2, R14
	ADD  R2, R17, R0
	BLT  tail

	// Start values prime1+prime2, prime2, 0, -prime1; the first block gives x.
	ADD   R7, R8, R3
	LDP.P 32(R1), (R9, R10)
	LDP   -16(R1), (R11, R12)
	MADD  R8, R3, R9, R3
	MADD  R8, R8, R10, R4
	MUL   R8, R11, R5
	MSUB  R8, R7, R12, R6
	ROR   $33, R3, R3
	ROR   $33, R4, R4
	NEG   R6, R6
	ROR   $33, R5, R5
	ROR   $33, R6, R6
	SUBS  $32, R14, R14
	BLT   merge

	PCALIGN $32
loop:
	LDP.P 32(R1), (R9, R10)
	LDP   -16(R1), (R11, R12)
	MUL   R8, R9, R9
	MUL   R8, R10, R10
	MUL   R8, R11, R11
	MUL   R8, R12, R12
	SUBS  $32, R14, R14
	ROUND(R3, R9)
	ROUND(R4, R10)
	ROUND(R5, R11)
	ROUND(R6, R12)
	BGE   loop

merge:
	// v = x*prime1 for the sum, v*prime2 = x*(prime1*prime2) for the merge
	MUL R7, R3, R9
	MUL R7, R4, R10
	MUL R7, R5, R11
	MUL R7, R6, R12
	MUL R19, R3, R3
	MUL R19, R4, R4
	ROR $63, R9, R9
	ROR $57, R10, R10
	MUL R19, R5, R5
	MUL R19, R6, R6
	ROR $52, R11, R11
	ROR $46, R12, R12
	ADD R9, R10, R10
	ADD R11, R12, R12
	ADD R10, R12, R0
	MERGE(R3)
	MERGE(R4)
	MERGE(R5)
	MERGE(R6)
	ADD R2, R0, R0

tail:
	TBZ   $4, R2, try8
	LDP.P 16(R1), (R9, R10)
	WORD8(R9)
	WORD8(R10)

try8:
	TBZ    $3, R2, try4
	MOVD.P 8(R1), R9
	WORD8(R9)

try4:
	TBZ     $2, R2, try2
	MOVWU.P 4(R1), R9
	MUL     R7, R9, R9
	EOR     R9, R0, R0
	ROR     $41, R0, R0
	MADD    R8, R15, R0, R0

try2:
	TBZ     $1, R2, try1
	MOVHU.P 2(R1), R9
	LSR     $8, R9, R10
	AND     $255, R9, R9
	BYTE(R9)
	BYTE(R10)

try1:
	TBZ   $0, R2, finalize
	MOVBU (R1), R9
	BYTE(R9)

finalize:
	EOR  R0>>33, R0, R0
	MUL  R8, R0, R0
	EOR  R0>>29, R0, R0
	MUL  R15, R0, R0
	EOR  R0>>32, R0, R0
	MOVD R0, ret+24(FP)
	RET
