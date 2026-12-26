// Linux user space support
// https://github.com/usbarmory/tamago
//
// Copyright (c) The TamaGo Authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.


#include "textflag.h"
#define SYS_getrandom		278

// func sys_getrandom(b []byte, n int)
TEXT ·sys_getrandom(SB), $0-32
	MOVD	b+0(FP), R0
	MOVD	n+24(FP), R1
	MOVW	$0, R2
	MOVW	$SYS_getrandom, R8
	SVC
	RET
