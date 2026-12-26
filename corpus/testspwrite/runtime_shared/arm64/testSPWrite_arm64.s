// Origin: golang/go, src/runtime/test_amd64.s (BSD-3-Clause).

// Copyright 2023 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

#include "textflag.h"

// Create a large frame to force stack growth. See https://go.dev/issue/62326.
//
// func testSPWrite()
TEXT ·testSPWrite(SB), 0, $16384-0
	// Write to SP: the assembler then marks the function as SPWRITE.
	MOVD	RSP, R0
	AND	$~0xf, R0, R1
	MOVD	R1, RSP
	MOVD	R0, RSP
	RET
