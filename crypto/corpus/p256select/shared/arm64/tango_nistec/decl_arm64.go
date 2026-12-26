package nistec

type p256Element [4]uint64

type P256Point struct{ x, y, z p256Element }

type p256Table [16]P256Point

//go:noescape
func p256Select(res *P256Point, table *p256Table, idx int)
