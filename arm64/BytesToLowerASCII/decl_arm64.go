package casetransform

// BytesToLowerASCII copies the first min(len(dst), len(src)) bytes of src to dst
// and replaces A-Z by a-z. All other bytes, also those of 0x80 and more, stay
// unchanged. dst may overlap src if it starts at or before it, on amd64 only at the
// same place or at least 15 bytes before. Any other overlap may give wrong results. It
// needs a CPU with SVE.
//
//go:noescape
func BytesToLowerASCII(dst, src []byte)
