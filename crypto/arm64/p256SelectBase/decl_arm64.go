package elliptic

// p256SelectBase copies the 64-byte entry idx-1 of a table with 64 entries to
// point, or 64 zero bytes if idx is not in 1..64. Only the low 32 bits of idx
// count. table must hold 512 words and point 8, the lengths are not checked.
// All entries are read whatever idx is, and neither the running time nor the
// addresses depend on idx. point may alias table.
//
//go:noescape
func p256SelectBase(point, table []uint64, idx int)
