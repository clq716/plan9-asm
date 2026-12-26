package matfuncs

import "testing"

func TestImpl_SubAVX64(t *testing.T)      { Require_SubAVX64(t); Check_SubAVX64(t) }
func BenchmarkImpl_SubAVX64(b *testing.B) { Require_SubAVX64(b); Measure_SubAVX64(b) }

func TestImpl_SubSSE64(t *testing.T)      { Require_SubSSE64(t); Check_SubSSE64(t) }
func BenchmarkImpl_SubSSE64(b *testing.B) { Require_SubSSE64(b); Measure_SubSSE64(b) }
