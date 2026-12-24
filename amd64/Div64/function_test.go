package matfuncs

import "testing"

func TestImpl_DivAVX64(t *testing.T)      { Require_DivAVX64(t); Check_DivAVX64(t) }
func BenchmarkImpl_DivAVX64(b *testing.B) { Require_DivAVX64(b); Measure_DivAVX64(b) }

func TestImpl_DivSSE64(t *testing.T)      { Require_DivSSE64(t); Check_DivSSE64(t) }
func BenchmarkImpl_DivSSE64(b *testing.B) { Require_DivSSE64(b); Measure_DivSSE64(b) }
