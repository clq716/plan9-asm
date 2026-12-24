#include "textflag.h"

TEXT ·Read(SB),NOSPLIT,$0
	DMB $0x9    // ISHLD: load-load barrier
	RET
