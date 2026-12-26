package p751

type FpX2 [2 * FpMaxWords]uint64

const FpMaxWords = 12

//go:noescape
func adlP751(z, x, y *FpX2)
