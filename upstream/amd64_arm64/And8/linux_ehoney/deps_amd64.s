// Copyright The Go Authors. All rights reserved. BSD-style license.
#include "textflag.h"

// ABI0 name adapter. Executes the original assembly.
TEXT ·And8(SB), NOSPLIT, $0-9
	JMP runtime∕internal∕atomic·And8(SB)
