package matfuncs

import "testing"

func TestImpl_DivAVX32(t *testing.T)      { Require_DivAVX32(t); Check_DivAVX32(t) }
func BenchmarkImpl_DivAVX32(b *testing.B) { Require_DivAVX32(b); Measure_DivAVX32(b) }

func TestImpl_DivSSE32(t *testing.T)      { Require_DivSSE32(t); Check_DivSSE32(t) }
func BenchmarkImpl_DivSSE32(b *testing.B) { Require_DivSSE32(b); Measure_DivSSE32(b) }
