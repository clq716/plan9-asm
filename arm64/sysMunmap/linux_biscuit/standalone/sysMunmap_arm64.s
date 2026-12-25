//go:build linux

// Origin: golang/go, src/runtime/sys_linux_arm64.s (BSD-3-Clause).

// Copyright 2014 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

#include "textflag.h"

#define SYS_munmap 215

// func sysMunmap(addr unsafe.Pointer, n uintptr)
TEXT ·sysMunmap(SB), NOSPLIT|NOFRAME, $0-16
	MOVD	·hackmode(SB), R0
	CBZ	R0, munmap_skip
	B	·hack_munmap(SB)
munmap_skip:
	MOVD	addr+0(FP), R0
	MOVD	n+8(FP), R1
	MOVD	$SYS_munmap, R8
	SVC
	CMN	$4095, R0
	BCC	ok
	MOVD	$0xf1, R0
	MOVW	R0, (R0) // crash
ok:
	RET
