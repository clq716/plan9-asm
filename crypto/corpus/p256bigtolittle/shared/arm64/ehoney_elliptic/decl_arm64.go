package elliptic

//go:noescape
func p256BigToLittle(res []uint64, in []byte)
