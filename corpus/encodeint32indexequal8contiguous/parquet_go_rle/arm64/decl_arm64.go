package rle

// encodeInt32IndexEqual8ContiguousNEON returns the index of the first group whose
// eight words are all equal, or len(words) if there is none. Any length is valid.
//
//go:noescape
func encodeInt32IndexEqual8ContiguousNEON(words [][8]int32) int
