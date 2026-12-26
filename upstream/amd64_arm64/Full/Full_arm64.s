#include "textflag.h"

TEXT ·Full(SB),NOSPLIT,$0
	DMB $0xb    // ISHLD: load-load barrier
	RET
