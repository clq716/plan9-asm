package p503

type Fp [FpMaxWords]uint64

type FpX2 [2 * FpMaxWords]uint64

const FpMaxWords = 12

//go:noescape
func mulP503(z *FpX2, x, y *Fp)
