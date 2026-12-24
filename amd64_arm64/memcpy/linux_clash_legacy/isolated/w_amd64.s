// Isolated wrapper: build tag + #include of the original target only.
// The linux_clash_legacy amd64 implementation is a thin include of the
// sibling linux_gvisor memcpy; the assembler mis-resolves nested/multi-level
// relative includes, so the byte-identical corpus copy ships as a .h in this
// directory (allowed: identical corpus-file copy).
//go:build amd64

#include "gvisor_memcpy_amd64.h"
