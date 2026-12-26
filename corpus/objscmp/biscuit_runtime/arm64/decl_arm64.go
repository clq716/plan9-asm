package runtime

type Resobjs_t [24]uint32

// Objscmp returns a mask whose bit i is set if int32(a[i]) > int32(b[i]), 0 <= i < 24.
// The comparison is signed although the elements are declared unsigned. a and b may
// be equal and need no alignment beyond that of uint32.
//
//go:noescape
func Objscmp(a *Resobjs_t, b *Resobjs_t) uint
