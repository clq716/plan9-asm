package compression

// fwht64NEON multiplies the 64 elements at x by 1/8 and replaces them by their
// Walsh-Hadamard transform in natural order. The butterflies run in the order of
// strides 1, 2, 4, ..., so the result has the bits of the amd64 version, also for
// infinities, zeros and subnormals.
//
//go:noescape
func fwht64NEON(x *float32)
