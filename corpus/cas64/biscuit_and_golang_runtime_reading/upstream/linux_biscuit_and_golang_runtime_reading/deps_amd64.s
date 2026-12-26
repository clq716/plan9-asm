// Copyright The Go Authors. All rights reserved. BSD-style license.
#include "textflag.h"

// ABI0 name adapter. Executes the original assembly.
TEXT ·Cas64(SB), NOSPLIT, $0-25
	JMP runtime∕internal∕atomic·Cas64(SB)
