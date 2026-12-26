//go:build amd64

// Isolated entry for _neg.
//
// The corpus entry file _neg_amd64.s is skipped by the go tool (file names
// starting with "_" are ignored), and its own #include "body/_neg_amd64.s" is
// resolved against the assembling package directory, so it cannot be included
// from here without copying assembly. This wrapper therefore includes the
// original AMD64 slice body/_neg_amd64.s verbatim: no instruction is added,
// removed or rewritten, and the TEXT symbol ·_neg is already package-relative,
// so no rebinding is needed.
#include "../body/_neg_amd64.s"
