// Origin: golang/go, src/runtime/atomic_arm64.s (BSD-3-Clause).

// Copyright 2014 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

#include "textflag.h"

// func Sfence()
TEXT ·Sfence(SB), NOSPLIT|NOFRAME, $0-0
	DMB	$0xa // ISHST: earlier stores before later stores
	RET
