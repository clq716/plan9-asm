//go:build linux && amd64

// Isolated entry for exit: bind the original TEXT symbols to this package
// (never to the host Go runtime) and include a byte-identical local copy
// of the resolved architecture body. No instruction is added or removed.
#define runtime·exit ·exit
#define runtime·hackmode ·hackmode
#include "_body_amd64.s"
