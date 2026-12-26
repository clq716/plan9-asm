package matfuncs

import "testing"

func TestImpl_LogAVX32(t *testing.T)      { Require_LogAVX32(t); Check_LogAVX32(t) }
func BenchmarkImpl_LogAVX32(b *testing.B) { Require_LogAVX32(b); Measure_LogAVX32(b) }

func TestImpl_LogSSE32(t *testing.T)      { Require_LogSSE32(t); Check_LogSSE32(t) }
func BenchmarkImpl_LogSSE32(b *testing.B) { Require_LogSSE32(b); Measure_LogSSE32(b) }
