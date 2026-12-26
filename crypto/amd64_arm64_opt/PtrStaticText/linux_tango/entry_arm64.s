//go:build !purego
// Copyright 2024 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

#include "textflag.h"

TEXT ·PtrStaticText(SB), $0-8
	MOVD $StaticText<>(SB), R1
	MOVD R1, ret+0(FP)
	RET
TEXT StaticText<>(SB), $0
	RET
