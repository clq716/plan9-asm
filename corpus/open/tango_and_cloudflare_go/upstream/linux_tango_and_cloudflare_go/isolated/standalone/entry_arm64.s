//go:build linux && arm64

// Isolated entry for open: bind the original TEXT symbol to this package
// (never to the host Go runtime) and include a byte-identical local copy
// of the resolved architecture body. No instruction is added or removed.
#define runtime·open ·open
#include "_body_arm64.s"
