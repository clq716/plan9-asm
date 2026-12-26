// Copyright The Go Authors. All rights reserved. BSD-style license.
#include "textflag.h"

// ABI0 name adapter. Executes the original assembly.
TEXT ·StorepNoWB(SB), NOSPLIT, $0-16
	JMP runtime∕internal∕atomic·StorepNoWB(SB)
