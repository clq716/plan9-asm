package big

type Word uint

//go:noescape
func shrVU(z, x []Word, s uint) (c Word)
