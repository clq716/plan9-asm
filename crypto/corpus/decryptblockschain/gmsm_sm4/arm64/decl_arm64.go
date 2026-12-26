package sm4

//go:noescape
func decryptBlocksChain(xk *uint32, dst, src []byte, iv *byte)
