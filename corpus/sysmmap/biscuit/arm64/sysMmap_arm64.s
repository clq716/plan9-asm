//go:build linux

// Origin: golang/go, src/runtime/sys_linux_arm64.s (BSD-3-Clause).

// Copyright 2014 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

#include "textflag.h"

#define SYS_mmap 222

// func sysMmap(addr unsafe.Pointer, n uintptr, prot, flags, fd int32, off uint32) (p unsafe.Pointer, err int)
TEXT ·sysMmap(SB), NOSPLIT|NOFRAME, $0-48
	MOVD	$·hackmode(SB), R0
	MOVD	(R0), R0
	CBZ	R0, mmap_skip
	B	·hack_mmap(SB)
mmap_skip:
	MOVD	addr+0(FP), R0
	MOVD	n+8(FP), R1
	MOVWU	prot+16(FP), R2
	MOVWU	flags+20(FP), R3
	MOVWU	fd+24(FP), R4
	MOVWU	off+28(FP), R5 // unsigned: a sign extension would break offsets from 2 GB on
	MOVD	$SYS_mmap, R8
	SVC
	CMN	$4095, R0
	BCC	ok
	NEG	R0, R0
	STP	(ZR, R0), p+32(FP)
	RET
ok:
	STP	(R0, ZR), p+32(FP)
	RET
