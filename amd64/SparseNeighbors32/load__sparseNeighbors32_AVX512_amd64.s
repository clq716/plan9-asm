//go:build amd64 && !nosimd

// Go ignores leading underscores in source filenames.
#include "__sparseNeighbors32_AVX512_amd64.s"
