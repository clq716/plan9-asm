#include "textflag.h"

// amd64TrampolineBase exposes the start of the fixed-size patch trampoline
// slots. The slots are part of a NOSPLIT|NOFRAME function with zero stack delta,
// so Go's runtime metadata remains valid while a patched function tail-jumps
// through one of them.
TEXT ·amd64TrampolineBase(SB),NOSPLIT,$0-8
	LEAQ amd64TrampolineSpace<>(SB), AX
	MOVQ AX, ret+0(FP)
	RET
