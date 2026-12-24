//go:build linux && amd64

// Isolated entry for rt_sigaction: bind the original TEXT symbol to this package
// (never to the host Go runtime) and include a byte-identical local copy
// of the resolved architecture body. No instruction is added or removed.
#define runtime·rt_sigaction ·rt_sigaction
#define runtime·hackmode ·hackmode
#include "_body_amd64.s"
