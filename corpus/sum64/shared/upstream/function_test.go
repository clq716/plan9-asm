package matfuncs

import "testing"

func TestImpl_SumAVX64(t *testing.T)      { Require_SumAVX64(t); Check_SumAVX64(t) }
func BenchmarkImpl_SumAVX64(b *testing.B) { Require_SumAVX64(b); Measure_SumAVX64(b) }

func TestImpl_SumSSE64(t *testing.T)      { Require_SumSSE64(t); Check_SumSSE64(t) }
func BenchmarkImpl_SumSSE64(b *testing.B) { Require_SumSSE64(b); Measure_SumSSE64(b) }
