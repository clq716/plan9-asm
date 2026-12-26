// Origin: vllm-project/semantic-router, src/semantic-router/pkg/embedding/vecmath/vecmath_arm64.go (Apache-2.0).

// From github.com/vllm-project/semantic-router, Apache-2.0, see its LICENSE file.

// Package upstream holds the NEON version of semantic-router as the baseline
// for the benchmark of the port in the parent directory.
package upstream

//go:noescape
func SquaredDistance64(a, b []float64) float64
