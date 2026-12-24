// Copyright 2009 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//
// System calls and other sys.stuff for AMD64, Linux
//


#include "include/4b3c812cf116780f_go_tls.h"
#include "textflag.h"
#define SYS_exit_group		231

TEXT runtime·exit(SB),NOSPLIT,$0-4
	MOVQ	runtime·hackmode(SB), DI
	TESTQ	DI, DI
	JZ	exit_skip
	JMP	·hack_exit(SB)
exit_skip:
	MOVL	code+0(FP), DI
	MOVL	$SYS_exit_group, AX
	SYSCALL
	RET
