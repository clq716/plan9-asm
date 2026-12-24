// Copyright 2009 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//
// System calls and other sys.stuff for AMD64, Linux
//


#include "include/4b3c812cf116780f_go_tls.h"
#include "textflag.h"
#define SYS_setittimer		38

TEXT runtime·setitimer(SB),NOSPLIT,$0-24
	MOVQ	runtime·hackmode(SB), AX
	TESTQ	AX, AX
	JZ	stim_skip
	JMP	·hack_setitimer(SB)
	INT	$3
stim_skip:
	MOVL	mode+0(FP), DI
	MOVQ	new+8(FP), SI
	MOVQ	old+16(FP), DX
	MOVL	$SYS_setittimer, AX
	SYSCALL
	RET
