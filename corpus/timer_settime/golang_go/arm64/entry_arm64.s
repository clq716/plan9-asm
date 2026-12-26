//go:build linux && arm64

// Isolated entry for timer_settime: bind the original TEXT symbol to this package
// (never to the host Go runtime) and include a byte-identical local copy
// of the resolved architecture body. No instruction is added or removed.
#define runtime·timer_settime ·timer_settime
// Copyright 2014 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//
// System calls and other sys.stuff for arm64, Linux
//


#include "include/3d9fd4ba01e38625_go_tls.h"
#include "textflag.h"
#include "include/ea02dbdbe31f4467_abi_arm64.h"
#define SYS_timer_settime	110

TEXT runtime·timer_settime(SB),NOSPLIT,$0-28
	MOVW	timerid+0(FP), R0
	MOVW	flags+4(FP), R1
	MOVD	new+8(FP), R2
	MOVD	old+16(FP), R3
	MOVD	$SYS_timer_settime, R8
	SVC
	MOVW	R0, ret+24(FP)
	RET
