package p751

type Fp [FpMaxWords]uint64

const FpMaxWords = 12

//go:noescape
func cswapP751(x, y *Fp, choice uint8)
