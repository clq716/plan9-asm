//go:build linux && arm64

// Isolated entry for memmove: bind the original TEXT symbol to this package
// and include a byte-identical local copy of the original arm64 body.
#define runtime·memmove ·memmove
#include "_body_arm64.s"
