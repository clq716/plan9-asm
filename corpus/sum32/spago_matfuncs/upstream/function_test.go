package matfuncs

import "testing"

func TestImpl_SumAVX32(t *testing.T)      { Require_SumAVX32(t); Check_SumAVX32(t) }
func BenchmarkImpl_SumAVX32(b *testing.B) { Require_SumAVX32(b); Measure_SumAVX32(b) }

func TestImpl_SumSSE32(t *testing.T)      { Require_SumSSE32(t); Check_SumSSE32(t) }
func BenchmarkImpl_SumSSE32(b *testing.B) { Require_SumSSE32(b); Measure_SumSSE32(b) }
