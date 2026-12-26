package aes

//go:noescape
func expandKeyAsm(nr int, key *byte, enc *uint32, dec *uint32)
