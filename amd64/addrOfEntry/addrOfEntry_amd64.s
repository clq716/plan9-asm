// Copyright 2018 the u-root Authors. All rights reserved
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// We want all the trampoline's assembly code to be located
// in a contiguous byte range in a compiled binary.
// Go compiler does not guarantee that. Still, current version
// of compiler puts all pieces together.

#include "textflag.h"

// func addrOfEntry() uintptr
TEXT ·addrOfEntry(SB), $0-8
	MOVQ	$entry(SB), AX
	MOVQ	AX, ret+0(FP)
	RET
