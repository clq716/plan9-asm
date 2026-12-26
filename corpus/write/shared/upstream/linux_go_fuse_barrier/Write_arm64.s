#include "textflag.h"

TEXT ·Write(SB),NOSPLIT,$0
	DMB $0xa    // ISHST: store-store barrier
	RET
