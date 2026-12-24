//go:build amd64

// Isolated wrapper (amd64): rebind package-qualified TEXT symbols
// to the current package so the corpus slice links standalone.
// No instruction is added or removed.
#define runtime·write biwrite·write
#define runtime·hackmode biwrite·hackmode
#include "../write_amd64.s"

// hack_write is the unreachable static jump target of the biscuit amd64 body.
TEXT ·hack_write(SB), NOSPLIT, $0
	RET
