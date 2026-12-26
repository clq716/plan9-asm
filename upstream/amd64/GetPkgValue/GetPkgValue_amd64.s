// Copyright © 2017 ChaiShushan <chaishushan{AT}gmail.com>.
// License: https://creativecommons.org/licenses/by-nc-sa/4.0/

#include "textflag.h"

// func GetPkgValue() int
TEXT ·GetPkgValue(SB), NOSPLIT, $0-8
	MOVQ ·gopkgValue(SB), AX
	MOVQ AX, ret+0(FP)
	RET
