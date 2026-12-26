package p384

type fp384 [48]byte

//go:noescape
func fp384Cmov(x, y *fp384, b int)
