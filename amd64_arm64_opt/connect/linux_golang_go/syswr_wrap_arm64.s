//go:build arm64

// Isolated wrapper (arm64): rebind the package-qualified TEXT symbols
// to the current package so the corpus slice links standalone.
// No instruction is added or removed.
#define runtime·connect syswr·connect
// Copyright 2014 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//
// System calls and other sys.stuff for arm64, Linux
//
// Copyright 2014 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

#ifdef GOOS_windows
// Offset of the TEB's ThreadLocalStoragePointer field, which points to the
// array of module TLS blocks indexed by _tls_index.
#ifdef GOARCH_386
#define TEB_ThreadLocalStoragePointer 0x2c
#else
#define TEB_ThreadLocalStoragePointer 0x58
#endif
#endif

#ifdef GOARCH_arm
#define LR R14
#endif

#ifdef GOARCH_amd64
#ifdef GOOS_windows
// get_tls loads the address of the current thread's g slot into r.
// It clobbers R11; r must differ from R11.
#define get_tls(r) \
	MOVL	_tls_index(SB), r /* 32-bit TLS index, zero-extended to 64 bits. */ \
	MOVQ	TEB_ThreadLocalStoragePointer(GS), R11 /* R11 is volatile in the host ABI. */ \
	MOVQ	(R11)(r*8), r \
	MOVQ	runtime·tls_g(SB), R11 \
	LEAQ	(r)(R11*1), r
#else
#define	get_tls(r)	MOVQ TLS, r
#endif
#define	g(r)	0(r)(TLS*1)
#endif

#ifdef GOARCH_386
#ifdef GOOS_windows
// get_tls2 lets callers preserve AX or load the TLS address into AX.
// r and scratch must differ; scratch is clobbered.
#define get_tls2(r, scratch) \
	MOVL	_tls_index(SB), r \
	MOVL	TEB_ThreadLocalStoragePointer(FS), scratch \
	MOVL	(scratch)(r*4), r \
	MOVL	runtime·tls_g(SB), scratch \
	LEAL	(r)(scratch*1), r
#define get_tls(r) get_tls2(r, AX)
#else
#define	get_tls(r)	MOVL TLS, r
#define	get_tls2(r, scratch)	MOVL TLS, r
#endif
#define	g(r)	0(r)(TLS*1)
#endif
#include "textflag.h"
// Copyright 2021 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Macros for transitioning from the host ABI to Go ABI0.
//
// These macros save and restore the callee-saved registers
// from the stack, but they don't adjust stack pointer, so
// the user should prepare stack space in advance.
// SAVE_R19_TO_R28(offset) saves R19 ~ R28 to the stack space
// of ((offset)+0*8)(RSP) ~ ((offset)+9*8)(RSP).
//
// SAVE_F8_TO_F15(offset) saves F8 ~ F15 to the stack space
// of ((offset)+0*8)(RSP) ~ ((offset)+7*8)(RSP).
//
// R29 is not saved because Go will save and restore it.

#define SAVE_R19_TO_R28(offset) \
	STP	(R19, R20), ((offset)+0*8)(RSP) \
	STP	(R21, R22), ((offset)+2*8)(RSP) \
	STP	(R23, R24), ((offset)+4*8)(RSP) \
	STP	(R25, R26), ((offset)+6*8)(RSP) \
	STP	(R27, g), ((offset)+8*8)(RSP)

#define RESTORE_R19_TO_R28(offset) \
	LDP	((offset)+0*8)(RSP), (R19, R20) \
	LDP	((offset)+2*8)(RSP), (R21, R22) \
	LDP	((offset)+4*8)(RSP), (R23, R24) \
	LDP	((offset)+6*8)(RSP), (R25, R26) \
	LDP	((offset)+8*8)(RSP), (R27, g) /* R28 */

#define SAVE_F8_TO_F15(offset) \
	FSTPD	(F8, F9), ((offset)+0*8)(RSP) \
	FSTPD	(F10, F11), ((offset)+2*8)(RSP) \
	FSTPD	(F12, F13), ((offset)+4*8)(RSP) \
	FSTPD	(F14, F15), ((offset)+6*8)(RSP)

#define RESTORE_F8_TO_F15(offset) \
	FLDPD	((offset)+0*8)(RSP), (F8, F9) \
	FLDPD	((offset)+2*8)(RSP), (F10, F11) \
	FLDPD	((offset)+4*8)(RSP), (F12, F13) \
	FLDPD	((offset)+6*8)(RSP), (F14, F15)
#define SYS_connect		203

// int connect(int fd, const struct sockaddr *addr, socklen_t len)
TEXT runtime·connect(SB),NOSPLIT,$0-28
	MOVW	fd+0(FP), R0
	MOVD	addr+8(FP), R1
	MOVW	len+16(FP), R2
	MOVD	$SYS_connect, R8
	SVC
	MOVW	R0, ret+24(FP)
	RET
