package delta

// decodeByteArraySVE writes len(suffix) values to dst and returns their total
// length. Value k consists of the first prefix[k] bytes of value k-1 and the
// next suffix[k] bytes of src.
//
// The caller guarantees len(prefix) >= len(suffix), that all lengths are not
// negative, that prefix[0] = 0 and prefix[k] <= prefix[k-1]+suffix[k-1], and
// that src and dst hold all the bytes. Unlike the amd64 original it reads and
// writes only these bytes, so no padding is needed. src and dst must not
// overlap. It needs a CPU with SVE.
//
//go:noescape
func decodeByteArraySVE(dst, src []byte, prefix, suffix []int32) int
