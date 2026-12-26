// Origin: golang/go, src/internal/runtime/atomic/atomic_arm64.s (BSD-3-Clause).

// Copyright 2014 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

#include "textflag.h"

// func storeRelease(address *atomic.Int64, value int64)
TEXT ·storeRelease(SB), NOSPLIT|NOFRAME, $0-16
	MOVD	address+0(FP), R0
	MOVD	value+8(FP), R1
	STLR	R1, (R0)
	RET
