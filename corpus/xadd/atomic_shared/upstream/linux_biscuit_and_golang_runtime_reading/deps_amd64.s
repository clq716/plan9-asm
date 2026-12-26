// Copyright The Go Authors. All rights reserved. BSD-style license.
#include "textflag.h"

// ABI0 name adapter. Executes the original assembly.
TEXT ·Xadd(SB), NOSPLIT, $0-20
	JMP runtime∕internal∕atomic·Xadd(SB)
