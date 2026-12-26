#include "textflag.h"

// func GetPkgValue() int
TEXT ·GetPkgValue(SB), NOSPLIT|NOFRAME, $0-8
	MOVD	·gopkgValue(SB), R0
	MOVD	R0, ret+0(FP)
	RET
