#include "textflag.h"

// func rdtsc() uint64
//
// CNTVCTSS_EL0 (FEAT_ECV) is the virtual counter read in program order, so no ISB is needed.
TEXT ·rdtsc(SB), NOSPLIT|NOFRAME, $0-8
	WORD	$0xd53be0c0 // mrs x0, cntvctss_el0
	MOVD	R0, ret+0(FP)
	RET
