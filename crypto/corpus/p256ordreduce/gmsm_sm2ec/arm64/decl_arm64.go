package sm2ec

type p256OrdElement = [4]uint64

//go:noescape
func p256OrdReduce(s *p256OrdElement)
