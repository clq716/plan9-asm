package calc

import (
	"math"
	"unsafe"
)

// __sparseNeighbors32SVE writes every i with signature&signatures[i] != 0 and
// norm2 + norms[i] - 2*dot(i) <= epsilon to output, in ascending order, and
// returns how many there are. dot(i) is the product of dense with the sparse
// vector indices[offsets[i]:offsets[i+1]], values[offsets[i]:offsets[i+1]],
// summed separately over even and odd entries without fused multiply-add, so
// the matches are the same as on amd64. A NaN distance is no match.
//
// The lengths are not checked: norms needs len(signatures) elements, offsets
// one more, and every index must lie inside dense. output needs
// len(signatures) elements; those after the returned count are undefined.
// output must not overlap the inputs.
// It needs a CPU with SVE; the vector length does not matter.
func __sparseNeighbors32SVE(
	dense []float32,
	signature uint64,
	norm2, epsilon float32,
	signatures []uint64,
	norms []float32,
	offsets []int32,
	indices []int32,
	values []float32,
	output []int32,
) int {
	return sparseNeighbors(unsafe.SliceData(dense), unsafe.SliceData(signatures), unsafe.SliceData(norms),
		unsafe.SliceData(offsets), unsafe.SliceData(indices), unsafe.SliceData(values), unsafe.SliceData(output),
		len(signatures), math.Float64frombits(signature), norm2, epsilon)
}

// sparseNeighbors is the search itself. The bits of signature are those of the
// uint64, a vector register takes them; the others are the elements of the
// slices and the length of signatures.
//
//go:noescape
func sparseNeighbors(dense *float32, signatures *uint64, norms *float32, offsets, indices *int32, values *float32, output *int32, n int, signature float64, norm2, epsilon float32) int
