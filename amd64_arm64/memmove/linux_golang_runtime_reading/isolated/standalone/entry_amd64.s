//go:build linux && amd64

// Isolated entry for memmove: bind the original TEXT symbol and its two
// runtime feature switches to this package, then include a byte-identical
// local copy of the original amd64 body. No instruction is changed.
#define runtime·memmove ·memmove
#define runtime·useAVXmemmove ·useAVXmemmove
#define runtime·support_erms ·support_erms
#include "_body_amd64.s"
