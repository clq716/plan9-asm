//go:build linux && arm64

// Isolated entry for sigaltstack: bind the original TEXT symbol to this package
// (never to the host Go runtime) and include a byte-identical local copy
// of the resolved architecture body. No instruction is added or removed.
#define runtime·sigaltstack ·sigaltstack
#include "_body_arm64.s"
