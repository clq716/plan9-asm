// Copyright The Go Authors. All rights reserved. BSD-style license.
#include "textflag.h"

// ABI0 name adapter. Executes the original assembly.
TEXT ·Xadd64(SB), NOSPLIT, $0-24
	JMP runtime∕internal∕atomic·Xadd64(SB)
