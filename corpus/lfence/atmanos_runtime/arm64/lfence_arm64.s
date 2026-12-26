// Origin: the barrier after gvisor/gvisor, pkg/sync/fence_arm64.s (Apache-2.0).

#include "textflag.h"

// func lfence()
TEXT ·lfence(SB), NOSPLIT|NOFRAME, $0-0
	DMB	$0x9 // ISHLD: earlier loads before later loads and stores
	RET
