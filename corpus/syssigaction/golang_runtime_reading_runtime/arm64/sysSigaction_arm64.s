//go:build linux

// Origin: golang/go, src/runtime/sys_linux_arm64.s (BSD-3-Clause).

// Copyright 2014 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

#include "textflag.h"

#define SYS_rt_sigaction 134

// func sysSigaction(sig uintptr, new, old *sigactiont, size uintptr) int32
TEXT ·sysSigaction(SB), NOSPLIT|NOFRAME, $0-36
	MOVD	sig+0(FP), R0
	MOVD	new+8(FP), R1
	MOVD	old+16(FP), R2
	MOVD	size+24(FP), R3
	MOVD	$SYS_rt_sigaction, R8
	SVC
	MOVW	R0, ret+32(FP)
	RET
