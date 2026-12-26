// Copyright 2009 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//
// System calls and other sys.stuff for AMD64, Linux
//


#include "include/4b3c812cf116780f_go_tls.h"
#include "textflag.h"
#define SYS_madvise		28

TEXT runtime·madvise(SB),NOSPLIT,$0
	MOVQ	runtime·hackmode(SB), DI
	TESTQ	DI, DI
	JZ	madvise_skip
	RET
madvise_skip:
	MOVQ	addr+0(FP), DI
	MOVQ	n+8(FP), SI
	MOVL	flags+16(FP), DX
	MOVQ	$SYS_madvise, AX
	SYSCALL
	// ignore failure - maybe pages are locked
	RET
