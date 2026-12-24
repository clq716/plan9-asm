// Copyright 2014 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//
// System calls and other sys.stuff for arm64, Linux
//


#include "include/3d9fd4ba01e38625_go_tls.h"
#include "textflag.h"
#include "include/ea02dbdbe31f4467_abi_arm64.h"
#define SYS_getpid		172

TEXT ·getpid(SB),NOSPLIT|NOFRAME,$0-8
	MOVD	$SYS_getpid, R8
	SVC
	MOVD	R0, ret+0(FP)
	RET
