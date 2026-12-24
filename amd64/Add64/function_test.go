package matfuncs

import "testing"

func TestImpl_AddAVX64(t *testing.T)      { Require_AddAVX64(t); Check_AddAVX64(t) }
func BenchmarkImpl_AddAVX64(b *testing.B) { Require_AddAVX64(b); Measure_AddAVX64(b) }

func TestImpl_AddSSE64(t *testing.T)      { Require_AddSSE64(t); Check_AddSSE64(t) }
func BenchmarkImpl_AddSSE64(b *testing.B) { Require_AddSSE64(b); Measure_AddSSE64(b) }
