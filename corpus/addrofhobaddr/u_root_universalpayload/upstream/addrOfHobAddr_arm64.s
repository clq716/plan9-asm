// Copyright 2024 the u-root Authors. All rights reserved
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build arm64 && !tinygo

#include "textflag.h"

// func addrOfHobAddr() uintptr
TEXT ·addrOfHobAddr(SB), $0-8
	MOVD	$hob_addr(SB), R0
	MOVD	R0, ret+0(FP)
	RET
