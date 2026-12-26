package hexutil

//go:noescape
func decodeBlocks(dst, src *byte, blocks int) (chars int)
