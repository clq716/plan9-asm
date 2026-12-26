#include "textflag.h"

// func orUint32(addr *uint32, val uint32)
TEXT ·orUint32(SB), NOSPLIT|NOFRAME, $0-12
	MOVD	addr+0(FP), R0
	MOVW	val+8(FP), R1
	PRFM	(R0), PSTL1KEEP // fetch the line for writing: otherwise the 920B may run the operation outside the L1 cache, 5x slower
	LDORALW	R1, (R0), R2 // the result is not needed, but with ZR the acquire half would be lost
	RET
