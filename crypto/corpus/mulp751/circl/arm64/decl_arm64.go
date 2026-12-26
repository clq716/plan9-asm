package p751

type Fp [FpMaxWords]uint64

type FpX2 [2 * FpMaxWords]uint64

const FpMaxWords = 12

//go:noescape
func mulP751(z *FpX2, x, y *Fp)
