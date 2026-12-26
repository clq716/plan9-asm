//go:build amd64 && !generic

// Isolated entry for _neg (celo bls12377).
//
// The corpus entry file _neg_amd64.s is skipped by the go tool (file names
// starting with "_" are ignored). Its only build constraint is the old-style
// "+build" comment (no //go:build line), so including it from here does not
// trigger the misplaced-//go:build assembler error. No instruction is added,
// removed or rewritten.
#include "../_neg_amd64.s"
