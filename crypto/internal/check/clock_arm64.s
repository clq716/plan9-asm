#include "textflag.h"

#define ADD10 \
	ADD	$1, R0; \
	ADD	$1, R0; \
	ADD	$1, R0; \
	ADD	$1, R0; \
	ADD	$1, R0; \
	ADD	$1, R0; \
	ADD	$1, R0; \
	ADD	$1, R0; \
	ADD	$1, R0; \
	ADD	$1, R0

// func addChain(n int)
// Performs n*100 additions that depend on each other.
TEXT ·addChain(SB), NOSPLIT, $0-8
	MOVD	n+0(FP), R1
loop:
	ADD10
	ADD10
	ADD10
	ADD10
	ADD10
	ADD10
	ADD10
	ADD10
	ADD10
	ADD10
	SUBS	$1, R1
	BNE	loop
	RET

// func dczid() uint64
TEXT ·dczid(SB), NOSPLIT, $0-8
	MRS	DCZID_EL0, R0
	MOVD	R0, ret+0(FP)
	RET
