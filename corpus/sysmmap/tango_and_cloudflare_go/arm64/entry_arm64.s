//go:build linux && arm64

// Isolated entry for sysMmap: bind the original TEXT symbol to this package
// (never to the host Go runtime) and include a byte-identical local copy
// of the resolved architecture body. No instruction is added or removed.
#define runtime·sysMmap ·sysMmap
// Copyright 2014 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//
// System calls and other sys.stuff for arm64, Linux
//


#include "include/253985b0412d66fd_go_tls.h"
#include "textflag.h"
#include "include/ea02dbdbe31f4467_abi_arm64.h"
#define SYS_mmap		222

TEXT runtime·sysMmap(SB),NOSPLIT|NOFRAME,$0
	MOVD	addr+0(FP), R0
	MOVD	n+8(FP), R1
	MOVW	prot+16(FP), R2
	MOVW	flags+20(FP), R3
	MOVW	fd+24(FP), R4
	MOVW	off+28(FP), R5

	MOVD	$SYS_mmap, R8
	SVC
	CMN	$4095, R0
	BCC	ok
	NEG	R0,R0
	MOVD	$0, p+32(FP)
	MOVD	R0, err+40(FP)
	RET
ok:
	MOVD	R0, p+32(FP)
	MOVD	$0, err+40(FP)
	RET
