#include "textflag.h"

// copy from go_tls.h
#define get_tls(r)	MOVL TLS, r
#define g(r)	0(r)(TLS*1)

// getg() uint64 - returns G from thread local storage of the current thread.
TEXT ·getg(SB), NOSPLIT, $0-8
	get_tls(CX)
	MOVQ g(CX), BX
	MOVQ BX, ret+0(FP)
	RET
