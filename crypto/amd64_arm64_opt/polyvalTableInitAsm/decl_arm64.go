package cipher

type polyvalAsmTable [256]byte

//go:noescape
func polyvalTableInitAsm(h *[16]byte, table *polyvalAsmTable)
