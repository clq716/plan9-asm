// Linux user space support
// https://github.com/usbarmory/tamago
//
// Copyright (c) The TamaGo Authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.


#include "textflag.h"

#define CLOCK_REALTIME 0
#define SYS_clock_gettime	228

// func sys_clock_gettime() int64
TEXT ·sys_clock_gettime(SB),NOSPLIT,$40-8
	SUBQ	$16, SP		// Space for results

	MOVL	$CLOCK_REALTIME, DI
	LEAQ	0(SP), SI
	MOVQ	$SYS_clock_gettime, AX
	SYSCALL

	MOVQ	0(SP), AX	// sec
	MOVQ	8(SP), DX	// nsec
	ADDQ	$16, SP

	IMULQ	$1000000000, AX
	ADDQ	DX, AX
	MOVQ	AX, ns+0(FP)

	RET
