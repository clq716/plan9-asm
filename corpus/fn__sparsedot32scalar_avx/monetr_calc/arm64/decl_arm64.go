package calc

// __sparseDot32ScalarSVE returns the sum of dense[indices[k]]*values[k] over
// k < count. Even and odd entries are summed separately without fused
// multiply-add, so the result is the same as on amd64. denseLength is ignored:
// every index must lie inside dense. count may be 0 and must not be negative.
// The slices may overlap. It needs a CPU with SVE.
//
//go:noescape
func __sparseDot32ScalarSVE(dense *float32, denseLength int, indices *int32, values *float32, count int) float32
