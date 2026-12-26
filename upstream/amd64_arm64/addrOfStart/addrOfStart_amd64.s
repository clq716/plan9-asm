// Copyright 2024 the u-root Authors. All rights reserved
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build amd64 && !tinygo

#include "textflag.h"

// func addrOfStart() uintptr
TEXT ·addrOfStart(SB), $0-8
	PCALIGN $32
	MOVQ	$trampoline_start(SB), AX
	MOVQ	AX, ret+0(FP)
	RET
