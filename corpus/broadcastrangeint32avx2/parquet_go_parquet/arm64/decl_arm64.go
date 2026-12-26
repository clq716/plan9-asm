package parquet

// broadcastRangeInt32SVE sets dst[i] = base + int32(i), wrapping around. Any length
// (0 included) is valid. It needs a CPU with SVE.
//
//go:noescape
func broadcastRangeInt32SVE(dst []int32, base int32)
