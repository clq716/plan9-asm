package cipher

type polyvalAsmTable [256]byte

//go:noescape
func polyvalBlocksUpdateAsm(table *polyvalAsmTable, y *[16]byte, blocks []byte)
