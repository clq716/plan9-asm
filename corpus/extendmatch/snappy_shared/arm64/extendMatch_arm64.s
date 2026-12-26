#include "textflag.h"

// func extendMatch(src []byte, i, j int) int
//
// R0 &src[i], R1 &src[j], R2 bytes left - 16, R3 j so far, R10 j + 128
TEXT ·extendMatch(SB), NOSPLIT, $0-48
	MOVD src_base+0(FP), R4
	MOVD i+24(FP), R0
	MOVD j+32(FP), R3
	MOVD src_len+8(FP), R2
	ADD  R4, R0, R0
	ADD  R4, R3, R1
	SUB  R3, R2, R2
	ADD  $128, R3, R10
	SUBS $16, R2, R2
	BLO  tail

loop16:
	MOVD (R0), R4
	MOVD (R1), R5
	MOVD 8(R0), R6
	MOVD 8(R1), R7
	EOR  R5, R4, R4
	EOR  R7, R6, R6
	CBNZ R4, first
	CBNZ R6, second
	ADD  $16, R3, R3
	ADD  $16, R0, R0
	ADD  $16, R1, R1
	SUBS $16, R2, R2
	BLO  tail
	CMP  R10, R3
	BNE  loop16

	// 128 bytes are equal: go on with four vectors at a time
	WORD $0x04bf5088 // rdvl x8, #4
	ADD  $16, R2, R9
	WORD $0x2518e3e0 // ptrue p0.b
	SUBS R8, R9, R9		// bytes left after the next four vectors
	BLO  loop16

vectors:
	WORD $0x85804000 // ldr z0, [x0]
	WORD $0x85804021 // ldr z1, [x1]
	WORD $0x85804402 // ldr z2, [x0, #1, mul vl]
	WORD $0x85804423 // ldr z3, [x1, #1, mul vl]
	WORD $0x2401a001 // cmpeq p1.b, p0/z, z0.b, z1.b
	WORD $0x85804804 // ldr z4, [x0, #2, mul vl]
	WORD $0x85804825 // ldr z5, [x1, #2, mul vl]
	WORD $0x2403a441 // cmpeq p1.b, p1/z, z2.b, z3.b
	WORD $0x85804c06 // ldr z6, [x0, #3, mul vl]
	WORD $0x85804c27 // ldr z7, [x1, #3, mul vl]
	WORD $0x2405a082 // cmpeq p2.b, p0/z, z4.b, z5.b
	WORD $0x2407a8c2 // cmpeq p2.b, p2/z, z6.b, z7.b
	WORD $0x25c24233 // nands p3.b, p0/z, p1.b, p2.b
	BNE  differ
	ADD  R8, R3, R3
	ADD  R8, R0, R0
	ADD  R8, R1, R1
	CBZ  R9, end
	SUBS R8, R9, R9
	BHS  vectors
	ADD  R9, R3, R3		// the last four vectors overlap the previous ones
	ADD  R9, R0, R0
	ADD  R9, R1, R1
	MOVD ZR, R9
	B    vectors

differ:	// add the number of equal bytes in front of the first difference
	WORD $0x2401a011 // cmpne p1.b, p0/z, z0.b, z1.b
	WORD $0x2403a052 // cmpne p2.b, p0/z, z2.b, z3.b
	WORD $0x2405a093 // cmpne p3.b, p0/z, z4.b, z5.b
	WORD $0x2407a0d4 // cmpne p4.b, p0/z, z6.b, z7.b
	WORD $0x25904021 // brkb p1.b, p0/z, p1.b
	WORD $0x2502c032 // brkpb p2.b, p0/z, p1.b, p2.b
	WORD $0x2503c053 // brkpb p3.b, p0/z, p2.b, p3.b
	WORD $0x252c8823 // incp x3, p1.b
	WORD $0x2504c074 // brkpb p4.b, p0/z, p3.b, p4.b
	WORD $0x252c8843 // incp x3, p2.b
	WORD $0x252c8863 // incp x3, p3.b
	WORD $0x252c8883 // incp x3, p4.b
	MOVD R3, ret+40(FP)
	RET

first:
	RBIT R4, R4
	CLZ  R4, R4
	ADD  R4>>3, R3, R3
	MOVD R3, ret+40(FP)
	RET

second:
	RBIT R6, R6
	CLZ  R6, R6
	ADD  $8, R3, R3
	ADD  R6>>3, R3, R3
	MOVD R3, ret+40(FP)
	RET

tail:	// R2 = bytes left - 16
	TBZ  $3, R2, tail4
	MOVD (R0), R4
	MOVD (R1), R5
	EOR  R5, R4, R4
	CBNZ R4, first
	ADD  $8, R0, R0
	ADD  $8, R1, R1
	ADD  $8, R3, R3

tail4:
	TBZ   $2, R2, tail2
	MOVWU (R0), R4
	MOVWU (R1), R5
	EOR   R5, R4, R4
	CBNZ  R4, first
	ADD   $4, R0, R0
	ADD   $4, R1, R1
	ADD   $4, R3, R3

tail2:
	TBZ   $1, R2, tail1
	MOVHU (R0), R4
	MOVHU (R1), R5
	EOR   R5, R4, R4
	CBNZ  R4, first
	ADD   $2, R0, R0
	ADD   $2, R1, R1
	ADD   $2, R3, R3

tail1:
	TBZ   $0, R2, end
	MOVBU (R0), R4
	MOVBU (R1), R5
	CMP   R4, R5
	CINC  EQ, R3, R3

end:
	MOVD R3, ret+40(FP)
	RET
