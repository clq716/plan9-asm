package parquet

// minBE128 returns the smallest value of data in big-endian (bytewise) order as a
// slice of data, or nil if data is empty. The first of several equal values is
// returned.
func minBE128(data [][16]byte) []byte {
	if len(data) == 0 {
		return nil
	}
	return data[minBE128Index(data)][:]
}

// minBE128Index returns the position of the smallest value; data must not be empty.
//
//go:noescape
func minBE128Index(data [][16]byte) int
