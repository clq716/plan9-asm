package parquet

// maxBE128 returns the largest value of data in big-endian (bytewise) order as a
// slice of data, or nil if data is empty. The first of several equal values is
// returned.
func maxBE128(data [][16]byte) []byte {
	if len(data) == 0 {
		return nil
	}
	return data[maxBE128Index(data)][:]
}

// maxBE128Index returns the position of the largest value; data must not be empty.
//
//go:noescape
func maxBE128Index(data [][16]byte) int
