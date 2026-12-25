package p503

type FpX2 [2 * FpMaxWords]uint64

const FpMaxWords = 12

//go:noescape
func adlP503(z, x, y *FpX2)
