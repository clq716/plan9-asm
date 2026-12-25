package sm2ec

type p256Element [4]uint64

type SM2P256Point struct{ x, y, z p256Element }

type p256Table [32]SM2P256Point

//go:noescape
func p256Select(res *SM2P256Point, table *p256Table, idx, limit int)
