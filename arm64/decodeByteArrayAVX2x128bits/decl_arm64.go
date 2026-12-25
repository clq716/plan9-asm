package delta

// decodeByteArraySVEx128bits writes len(suffix) values to dst and returns
// their total length. Value k consists of the first prefix[k] bytes of value
// k-1 (zeros for k = 0) and the next suffix[k] bytes of src. It is fastest if
// all values have 16 bytes and correct for every length.
//
// The caller guarantees len(prefix) >= len(suffix), that all lengths are not
// negative, that prefix[0] <= 16 and prefix[k] <= prefix[k-1]+suffix[k-1], and that
// src and dst hold all the bytes. Unlike the amd64 original it reads and writes only
// these bytes, so no padding is needed. src and dst must not overlap.
//
// parquet-go does not check the value lengths first, so a corrupt file can lead to
// longer values. The amd64 original writes only the first 16 bytes of each part then
// and leaves what dst held before in the result.
// It needs a CPU with SVE.
//
//go:noescape
func decodeByteArraySVEx128bits(dst, src []byte, prefix, suffix []int32) int
