// Copyright 2009 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//
// System calls and other sys.stuff for AMD64, Linux
//


#include "include/4b3c812cf116780f_go_tls.h"
#include "textflag.h"
#define SYS_gettid		186
#define SYS_tkill		200

TEXT runtime·raise(SB),NOSPLIT,$0
	MOVL	$SYS_gettid, AX
	SYSCALL
	MOVL	AX, DI	// arg 1 tid
	MOVL	sig+0(FP), SI	// arg 2
	MOVL	$SYS_tkill, AX
	SYSCALL
	RET
