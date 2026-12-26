//go:build linux && arm64

// Isolated entry for rt_sigaction: bind the original TEXT symbol to this package
// (never to the host Go runtime) and include a byte-identical local copy
// of the resolved architecture body. No instruction is added or removed.
#define runtime·rt_sigaction ·rt_sigaction
// Copyright 2014 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//
// System calls and other sys.stuff for arm64, Linux
//


#include "include/4b3c812cf116780f_go_tls.h"
#include "textflag.h"
#define SYS_rt_sigaction	134

TEXT runtime·rt_sigaction(SB),NOSPLIT|NOFRAME,$0-36
	MOVD	sig+0(FP), R0
	MOVD	new+8(FP), R1
	MOVD	old+16(FP), R2
	MOVD	size+24(FP), R3
	MOVD	$SYS_rt_sigaction, R8
	SVC
	MOVW	R0, ret+32(FP)
	RET
