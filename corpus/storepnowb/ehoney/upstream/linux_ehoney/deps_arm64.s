// Copyright The Go Authors. All rights reserved. BSD-style license.
#include "textflag.h"

// ABI0 name adapter. Executes the original assembly.
TEXT ·StorepNoWB(SB), NOSPLIT, $0-16
	JMP runtime∕internal∕atomic·StorepNoWB(SB)

// Original tail target from tool/go/src/runtime/internal/atomic/atomic_arm64.s
TEXT runtime∕internal∕atomic·Store64(SB), NOSPLIT, $0-16
	MOVD	ptr+0(FP), R0
	MOVD	val+8(FP), R1
	STLR	R1, (R0)
	RET
