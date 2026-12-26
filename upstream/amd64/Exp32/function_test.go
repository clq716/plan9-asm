package matfuncs

import "testing"

func TestImpl_ExpAVX32(t *testing.T)      { Require_ExpAVX32(t); Check_ExpAVX32(t) }
func BenchmarkImpl_ExpAVX32(b *testing.B) { Require_ExpAVX32(b); Measure_ExpAVX32(b) }

func TestImpl_ExpSSE32(t *testing.T)      { Require_ExpSSE32(t); Check_ExpSSE32(t) }
func BenchmarkImpl_ExpSSE32(b *testing.B) { Require_ExpSSE32(b); Measure_ExpSSE32(b) }
