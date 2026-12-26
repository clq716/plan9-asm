//go:build linux

// Origin: the definition of the levels after intel/fastgo, internal/cpu/detect_arm64.s (BSD-3-Clause).

#include "textflag.h"

// func cpuArchLevel() int
TEXT ·cpuArchLevel(SB), NOSPLIT|NOFRAME, $0-8
	MRS	ID_AA64PFR0_EL1, R0
	MRS	ID_AA64ZFR0_EL1, R1
	MOVD	$ret+0(FP), R2
	B	level<>(SB)

// func levelOf(pfr0, zfr0 uint64) int
TEXT ·levelOf(SB), NOSPLIT|NOFRAME, $0-24
	MOVD	pfr0+0(FP), R0
	MOVD	zfr0+8(FP), R1
	MOVD	$ret+16(FP), R2
	B	level<>(SB)

// level stores the level for the register values R0 and R1 at (R2).
TEXT level<>(SB), NOSPLIT|NOFRAME, $0-0
	UBFX	$32, R0, $4, R3 // SVE: 0 if absent
	ANDS	$0xf, R1, R4    // SVEver: 0 is SVE without SVE2
	MOVD	$2, R5
	CINC	NE, R5, R5
	CMP	$0, R3
	CSINC	NE, R5, ZR, R5  // 1 without SVE
	TST	$(1<<23), R0    // AdvSIMD: 0 and 1 are NEON, 15 means absent
	CSEL	EQ, R5, ZR, R5
	MOVD	R5, (R2)
	RET
