//go:build linux && arm64

// Isolated entry for raise: bind the original TEXT symbol to this package
// (never to the host Go runtime) and include a byte-identical local copy
// of the resolved architecture body. No instruction is added or removed.
#define runtime·raise ·raise
// Copyright 2014 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//
// System calls and other sys.stuff for arm64, Linux
//


#include "include/4b3c812cf116780f_go_tls.h"
#include "textflag.h"
#define SYS_gettid		178
#define SYS_tkill		130

TEXT runtime·raise(SB),NOSPLIT|NOFRAME,$0
	MOVD	$SYS_gettid, R8
	SVC
	MOVW	R0, R0	// arg 1 tid
	MOVW	sig+0(FP), R1	// arg 2
	MOVD	$SYS_tkill, R8
	SVC
	RET
