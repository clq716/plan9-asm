// Origin: the instruction sequence after gvisor/gvisor, pkg/atomicbitops/atomicbitops_arm64.s (Apache-2.0).

#include "textflag.h"

// func Or64(ptr *uint64, v uint64)
TEXT ·Or64(SB), NOSPLIT|NOFRAME, $0-16
	MOVD	ptr+0(FP), R0
	MOVD	v+8(FP), R1
	PRFM	(R0), PSTL1KEEP // get the line for writing, otherwise the 920B may do the operation outside the L1 cache, 4x slower
	LDORALD	R1, (R0), R2 // R2 is not used, but with ZR the acquire half would be lost
	RET
