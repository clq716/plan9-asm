// Copyright 2009 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.


#include "include/4b3c812cf116780f_go_tls.h"
#include "funcdata.h"
#include "textflag.h"

TEXT ·rflags(SB), NOSPLIT, $0-8
	PUSHFQ
	POPQ	AX
	MOVQ	AX, ret+0(FP)
	RET
