#include "textflag.h"

#define PTR  R0
#define LEN  R1
#define HASH R2
#define K0   R3
#define K1   R4
#define K2   R5
#define K3   R6

// STEP mixes the 32 bytes a-d into v0-v3 = R7-R10. MUL and ADD instead of MADD
// keep the multiplication off the loop-carried path of three cycles (add,
// rotate, add); MADD was 10% slower.
#define STEP(a, b, c, d) \
	MUL K0, a, a     \
	MUL K1, b, b     \
	ADD a, R7, R7    \
	ADD b, R8, R8    \
	ROR $29, R7, R7  \
	ROR $29, R8, R8  \
	ADD R9, R7, R7   \
	ADD R10, R8, R8  \
	MUL K2, c, c     \
	MUL K3, d, d     \
	ADD c, R9, R9    \
	ADD d, R10, R10  \
	ROR $29, R9, R9  \
	ROR $29, R10, R10 \
	ADD R7, R9, R9   \
	ADD R8, R10, R10

// func Hash64Str(buffer string, seed uint64) uint64
TEXT ·Hash64Str(SB), NOSPLIT, $0-32
	MOVD buffer_base+0(FP), PTR
	MOVD buffer_len+8(FP), LEN
	MOVD seed+16(FP), HASH
	MOVD $0xD6D018F5, K0
	MOVD $0xA2AA033B, K1
	MOVD $0x62992FC1, K2
	MOVD $0x30BC5B29, K3
	ADD  K2, HASH, HASH
	MUL  K0, HASH, HASH
	SUBS $32, LEN, R16
	BLT  tail16

	MOVD HASH, R7
	MOVD HASH, R8
	MOVD HASH, R9
	MOVD HASH, R10
	SUBS $32, R16, R16
	BLT  last32

	PCALIGN $32
loop:
	LDP    (PTR), (R13, R14)
	LDP    16(PTR), (R15, R17)
	LDP    32(PTR), (R19, R20)
	LDP    48(PTR), (R21, R22)
	ADD    $64, PTR, PTR
	STEP(R13, R14, R15, R17)
	STEP(R19, R20, R21, R22)
	SUBS   $64, R16, R16
	BGE    loop

last32:
	TBZ $5, LEN, mix
	LDP.P 32(PTR), (R13, R14)
	LDP   -16(PTR), (R15, R17)
	STEP(R13, R14, R15, R17)

	// v2 ^= ror((v0+v3)*k0 + v1, 37) * k1
	// v3 ^= ror((v1+v2)*k1 + v0, 37) * k0
	// v0 ^= ror((v0+v2)*k0 + v3, 37) * k1
	// v1 ^= ror((v1+v3)*k1 + v2, 37) * k0
	// The products are split so that the latest operand enters last.
mix:
	ADD  R7, R10, R11
	MADD K1, R7, R8, R12
	MADD K0, R8, R11, R11
	ROR  $37, R11, R11
	MUL  K1, R11, R11
	EOR  R11, R9, R9
	MADD K1, R12, R9, R12
	ADD  R7, R9, R11
	MADD K1, R9, R8, R13
	MUL  K0, R11, R11
	ROR  $37, R12, R12
	MUL  K0, R12, R12
	EOR  R12, R10, R10
	ADD  R10, R11, R11
	MADD K1, R13, R10, R13
	ROR  $37, R11, R11
	ROR  $37, R13, R13
	MUL  K1, R11, R11
	MUL  K0, R13, R13
	EOR  R11, R7, R7
	EOR  R13, R8, R8
	EOR  R7, R8, R8
	ADD  R8, HASH, HASH

tail16:
	TBZ   $4, LEN, tail8
	LDP.P 16(PTR), (R7, R8)
	MUL   K2, R7, R7
	MUL   K2, R8, R8
	ADD   HASH, R7, R7
	ADD   HASH, R8, R8
	ROR   $29, R7, R7
	ROR   $29, R8, R8
	MUL   K3, R7, R7
	MUL   K3, R8, R8
	MUL   K0, R7, R9
	MUL   K3, R8, R10
	ROR   $21, R9, R9
	ROR   $21, R10, R10
	ADD   R8, R9, R9
	EOR   R9, R7, R7
	ADD   R7, R10, R10
	EOR   R10, R8, R8
	ADD   R8, HASH, HASH

tail8:
	TBZ    $3, LEN, tail4
	MOVD.P 8(PTR), R7
	MUL    K3, R7, R7
	ADD    R7, HASH, HASH
	ROR    $55, HASH, R8
	MUL    K1, R8, R8
	EOR    R8, HASH, HASH

tail4:
	TBZ     $2, LEN, tail2
	MOVWU.P 4(PTR), R7
	MUL     K3, R7, R7
	ADD     R7, HASH, HASH
	ROR     $26, HASH, R8
	MUL     K1, R8, R8
	EOR     R8, HASH, HASH

tail2:
	TBZ     $1, LEN, tail1
	MOVHU.P 2(PTR), R7
	MUL     K3, R7, R7
	ADD     R7, HASH, HASH
	ROR     $48, HASH, R8
	MUL     K1, R8, R8
	EOR     R8, HASH, HASH

tail1:
	TBZ   $0, LEN, done
	MOVBU (PTR), R7
	MUL   K3, R7, R7
	ADD   R7, HASH, HASH
	ROR   $37, HASH, R8
	MUL   K1, R8, R8
	EOR   R8, HASH, HASH

done:
	ROR  $28, HASH, R8
	EOR  R8, HASH, HASH
	MUL  K0, HASH, HASH
	ROR  $29, HASH, R8
	EOR  R8, HASH, HASH
	MOVD HASH, ret+24(FP)
	RET
