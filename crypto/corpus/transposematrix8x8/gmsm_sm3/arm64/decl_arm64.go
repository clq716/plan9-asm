package sm3

// transposeMatrix8x8 transposes an 8x8 matrix of words in place. dig points to
// a table of eight row pointers, which is only read. The rows can be anywhere
// but must not overlap each other or the table.
//
//go:noescape
func transposeMatrix8x8(dig **[8]uint32)
