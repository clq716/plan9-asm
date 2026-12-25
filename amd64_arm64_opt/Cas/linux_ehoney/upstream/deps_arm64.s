// Copyright The Go Authors. All rights reserved. BSD-style license.
#include "textflag.h"

// ABI0 name adapter. Executes the original assembly.
TEXT ·Cas(SB), NOSPLIT, $0-17
	JMP runtime∕internal∕atomic·Cas(SB)
