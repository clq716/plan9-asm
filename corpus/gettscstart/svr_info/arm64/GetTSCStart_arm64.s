// Origin: ISB and MRS CNTVCT_EL0 after gvisor/gvisor, pkg/sentry/time/tsc_arm64.s (Apache-2.0).

#include "textflag.h"

// func GetTSCStart() uint64
TEXT ·GetTSCStart(SB), NOSPLIT|NOFRAME, $0-8
	ISB	$15 // finish the instructions before the call first, as CPUID does on amd64
	MRS	CNTVCT_EL0, R0
	MOVD	R0, ret+0(FP)
	RET
