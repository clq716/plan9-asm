#include "textflag.h"

// func xorUint64(addr *uint64, val uint64)
TEXT ·xorUint64(SB), NOSPLIT|NOFRAME, $0-16
	MOVD	addr+0(FP), R0
	MOVD	val+8(FP), R1
	PRFM	(R0), PSTL1KEEP // fetch the line for writing: otherwise the 920B may run the operation outside the L1 cache, 5x slower
	LDEORALD	R1, (R0), R2 // the result is not needed, but with ZR the acquire half would be lost
	RET
