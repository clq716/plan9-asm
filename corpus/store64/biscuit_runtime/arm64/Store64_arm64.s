// Origin: golang/go, src/internal/runtime/atomic/atomic_arm64.s (BSD-3-Clause).

// Copyright 2014 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

#include "textflag.h"

// func Store64(ptr *uint64, v uint64)
TEXT ·Store64(SB), NOSPLIT|NOFRAME, $0-16
	MOVD	ptr+0(FP), R0
	MOVD	v+8(FP), R1
	STLR	R1, (R0)
	RET
