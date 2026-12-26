package bn256

type gfP [4]uint64

var p2 = [4]uint64{0xe56f9b27e351457d, 0x21f2934b1a7aeedb, 0xd603ab4ff58ec745, 0xb640000002a3a6f1}

//go:noescape
func gfpAdd(c, a, b *gfP)
