// Copyright 2009 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//
// System calls and other sys.stuff for AMD64, Linux
//


#include "include/4b3c812cf116780f_go_tls.h"
#include "textflag.h"
#define SYS_write		1

TEXT runtime·write(SB),NOSPLIT,$0-28
	MOVQ	runtime·hackmode(SB), DI
	TESTQ	DI, DI
	JZ	write_skip
	JMP	·hack_write(SB)
write_skip:
	MOVQ	fd+0(FP), DI
	MOVQ	p+8(FP), SI
	MOVL	n+16(FP), DX
	MOVL	$SYS_write, AX
	SYSCALL
	CMPQ	AX, $0xfffffffffffff001
	JLS	2(PC)
	MOVL	$-1, AX
	MOVL	AX, ret+24(FP)
	RET
