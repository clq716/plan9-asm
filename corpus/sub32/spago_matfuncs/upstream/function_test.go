package matfuncs

import "testing"

func TestImpl_SubAVX32(t *testing.T)      { Require_SubAVX32(t); Check_SubAVX32(t) }
func BenchmarkImpl_SubAVX32(b *testing.B) { Require_SubAVX32(b); Measure_SubAVX32(b) }

func TestImpl_SubSSE32(t *testing.T)      { Require_SubSSE32(t); Check_SubSSE32(t) }
func BenchmarkImpl_SubSSE32(b *testing.B) { Require_SubSSE32(b); Measure_SubSSE32(b) }
