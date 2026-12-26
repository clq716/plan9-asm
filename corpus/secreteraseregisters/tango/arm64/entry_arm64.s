//go:build linux && arm64

// Isolated entry: include a byte-identical local copy of the original
// secretEraseRegisters_arm64.s body.
// Copyright 2024 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.


#include "textflag.h"
#include "funcdata.h"

TEXT ·secretEraseRegisters(SB),NOFRAME|NOSPLIT,$0-0
	MOVD	ZR, R0
	MOVD	ZR, R26
	JMP ·secretEraseRegistersMcall(SB)
