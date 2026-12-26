// Copyright The Go Authors. All rights reserved. BSD-style license.
#include "textflag.h"

// ABI0 name adapter. Executes the original assembly.
TEXT ·Xchg64(SB), NOSPLIT, $0-24
	JMP runtime∕internal∕atomic·Xchg64(SB)
