//go:build amd64 && !nosimd

// Go ignores leading underscores in source filenames.
#include "__sparseNeighbors32_AVX512VL_amd64.s"
