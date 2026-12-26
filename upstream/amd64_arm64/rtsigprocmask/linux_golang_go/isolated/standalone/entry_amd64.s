//go:build linux && amd64

// Isolated entry for rtsigprocmask: bind the original TEXT symbol to this package
// (never to the host Go runtime) and include a byte-identical local copy
// of the resolved architecture body. No instruction is added or removed.
#define runtime·rtsigprocmask ·rtsigprocmask
#include "_body_amd64.s"
