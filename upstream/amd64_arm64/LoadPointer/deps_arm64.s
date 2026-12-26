// Copyright The Go Authors. All rights reserved. BSD-style license.
#include "textflag.h"

// Original tail target from src/sync/atomic/asm_arm64.s
TEXT ·LoadUint64(SB),NOSPLIT,$0-16
	MOVD	addr+0(FP), R0
	LDAR	(R0), R0
	MOVD	R0, val+8(FP)
	RET
