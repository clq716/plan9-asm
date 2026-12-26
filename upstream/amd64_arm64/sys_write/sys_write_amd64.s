// Linux user space support
// https://github.com/usbarmory/tamago
//
// Copyright (c) The TamaGo Authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.


#include "textflag.h"

#define SYS_write		1

// func sys_write(c *byte)
TEXT ·sys_write(SB),NOSPLIT,$0-8
	MOVQ	$1, DI		// fd
	MOVQ	c+0(FP), SI	// p
	MOVL	$1, DX		// n
	MOVL	$SYS_write, AX
	SYSCALL
	RET
