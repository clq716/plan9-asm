//go:build amd64 && !nosimd

// Go ignores leading underscores in source filenames.
#include "__sparseDot32Scalar_AVX_amd64.s"
