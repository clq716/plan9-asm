#include "textflag.h"

TEXT ·Read(SB),NOSPLIT,$0
	RET         // x86 TSO: loads not reordered past loads
