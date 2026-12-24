// Copyright The Go Authors. All rights reserved. BSD-style license.
#include "textflag.h"

// ABI0 name adapter. Executes the original assembly.
TEXT ·Store(SB), NOSPLIT, $0-12
	JMP runtime∕internal∕atomic·Store(SB)
