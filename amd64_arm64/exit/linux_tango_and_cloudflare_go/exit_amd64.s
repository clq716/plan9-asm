// Copyright 2009 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//
// System calls and other sys.stuff for AMD64, Linux
//


#include "include/253985b0412d66fd_go_tls.h"
#include "textflag.h"
#include "include/7832f3b0a3d91852_abi_amd64.h"
#define SYS_exit_group		231

TEXT runtime·exit(SB),NOSPLIT,$0-4
	MOVL	code+0(FP), DI
	MOVL	$SYS_exit_group, AX
	SYSCALL
	RET
