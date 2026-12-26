//go:build amd64

// wrapper for ../combinedBoundsInt64AVX512_amd64.s: see wrapper_default.s
// (colliding swap32 GLOBL rebound; instructions unchanged).
#define swap32 swap32_avx512
#include "../combinedBoundsInt64AVX512_amd64.s"
