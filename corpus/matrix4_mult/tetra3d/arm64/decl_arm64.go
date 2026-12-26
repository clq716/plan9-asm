// Origin: Matrix4 after SolarLune/tetra3d, matrix.go (MIT).

package tetra3d

// Matrix4 is a matrix of four rows, as in github.com/SolarLune/tetra3d.
type Matrix4 [4][4]float32

// Matrix4_Mult returns the product matrix*other. The four products of an element
// are added from left to right without fused operations, so the result has the
// bits of the amd64 version, also for infinities, zeros and subnormals.
//
// The compiler inlines this wrapper, which saves the copies of the operands and
// of the result that a call of an assembly function with these parameters makes.
func Matrix4_Mult(matrix Matrix4, other Matrix4) (r Matrix4) {
	matrix4Mult(&r, &matrix, &other)
	return r
}

// matrix4Mult sets *r = *m * *o. All operands are read before r is written, so
// r may be m or o.
//
//go:noescape
func matrix4Mult(r, m, o *Matrix4)
