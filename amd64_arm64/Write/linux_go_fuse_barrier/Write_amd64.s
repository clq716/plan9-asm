#include "textflag.h"

TEXT ·Write(SB),NOSPLIT,$0
	RET         // x86 TSO: stores not reordered past stores
