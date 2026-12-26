// Linux user space support
// https://github.com/usbarmory/tamago
//
// Copyright (c) The TamaGo Authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.


#include "textflag.h"

#define SYS_write		64

// func sys_write(c *byte)
TEXT ·sys_write(SB),NOSPLIT,$0-8
	MOVW	$1, R0		// fd
	MOVD	c+0(FP), R1	// p
	MOVD	$1, R2		// n
	MOVW	$SYS_write, R8
	SVC
	RET
