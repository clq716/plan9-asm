//go:build amd64 && !appengine
// +build amd64,!appengine

package roaring

// fillLeastSignificant16bitsVector is implemented in fillbits_vbmi2_amd64.s.
// It is only called when useVectorFill reports that the CPU can run it.
//
// It returns the position after the last value written, or -1, without writing
// past the end of x, when the values do not fit in x. The caller then runs the
// scalar loop, which panics at the slice bound.
//
//go:noescape
func fillLeastSignificant16bitsVector(bitmap []uint64, x []uint32, pos int, mask uint32) int
