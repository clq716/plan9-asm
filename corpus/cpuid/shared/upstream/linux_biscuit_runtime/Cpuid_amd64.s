// Copyright 2009 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.


#include "include/4b3c812cf116780f_go_tls.h"
#include "funcdata.h"
#include "textflag.h"

TEXT runtime·Cpuid(SB), NOSPLIT, $0-24
	XORQ	AX, AX
	XORQ	CX, CX
	MOVL	eax+0(FP), AX
	MOVL	ecx+4(FP), CX
	CPUID
	MOVL	AX, ret+8(FP)
	MOVL	BX, ret+12(FP)
	MOVL	CX, ret+16(FP)
	MOVL	DX, ret+20(FP)
	RET
