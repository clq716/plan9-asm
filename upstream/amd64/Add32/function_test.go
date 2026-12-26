package matfuncs

import "testing"

func TestImpl_AddAVX32(t *testing.T)      { Require_AddAVX32(t); Check_AddAVX32(t) }
func BenchmarkImpl_AddAVX32(b *testing.B) { Require_AddAVX32(b); Measure_AddAVX32(b) }

func TestImpl_AddSSE32(t *testing.T)      { Require_AddSSE32(t); Check_AddSSE32(t) }
func BenchmarkImpl_AddSSE32(b *testing.B) { Require_AddSSE32(b); Measure_AddSSE32(b) }
