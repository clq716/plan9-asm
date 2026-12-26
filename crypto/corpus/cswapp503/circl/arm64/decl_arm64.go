package p503

type Fp [FpMaxWords]uint64

const FpMaxWords = 12

//go:noescape
func cswapP503(x, y *Fp, choice uint8)
