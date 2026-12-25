// Origin: golang/go, src/runtime/atomic_arm64.s (BSD-3-Clause).

// Copyright 2014 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

#include "textflag.h"

// func Mfence()
TEXT ·Mfence(SB), NOSPLIT|NOFRAME, $0-0
	DMB	$0xb // ISH: earlier loads and stores before later loads and stores
	RET
