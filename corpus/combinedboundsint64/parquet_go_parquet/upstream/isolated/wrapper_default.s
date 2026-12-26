//go:build amd64

// wrapper for ../combinedBoundsInt64_amd64.s: the corpus directory contains two
// .s files that both define the GLOBL DATA symbol swap32 under the same build
// tag, which makes the parent package unlinkable without modifying the corpus.
// Rebinding the symbol per wrapper keeps both implementations linkable in one
// test package. No instructions are added or changed.
#define swap32 swap32_default
#include "../combinedBoundsInt64_amd64.s"
