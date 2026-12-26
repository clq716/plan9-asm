// Written for this port (Kunpeng 920B) from the semantics of gmsm's xts_arm64.s:
// the doubling in general registers (about three dependent operations per tweak)
// instead of vector code with transfers to general registers.

#include "textflag.h"

// func doubleTweaks(tweak *[blockSize]byte, tweaks []byte, isGB bool)
TEXT ·doubleTweaks(SB), NOSPLIT, $0-33
	MOVD  tweak+0(FP), R0
	MOVD  tweaks_base+8(FP), R1
	MOVD  tweaks_len+16(FP), R6
	MOVBU isGB+32(FP), R7
	LDP   (R0), (R2, R3)
	LSR   $4, R6, R6
	CBZ   R6, done                // the official code needs at least one block
	CBNZ  R7, gb

loop:
	STP.P (R2, R3), 16(R1)
	ASR   $63, R3, R4
	EXTR  $63, R2, R3, R3
	AND   $0x87, R4, R4
	EOR   R2<<1, R4, R2
	SUB   $1, R6
	CBNZ  R6, loop

done:
	STP   (R2, R3), (R0)
	RET

gb:
	REV   R2, R2
	REV   R3, R3
	MOVD  $0xE100000000000000, R5

gbLoop:
	REV   R2, R8
	REV   R3, R9
	STP.P (R8, R9), 16(R1)
	LSL   $63, R3, R4
	ASR   $63, R4, R4
	EXTR  $1, R3, R2, R3
	AND   R5, R4, R4
	EOR   R2>>1, R4, R2
	SUB   $1, R6
	CBNZ  R6, gbLoop
	REV   R2, R2
	REV   R3, R3
	STP   (R2, R3), (R0)
	RET
