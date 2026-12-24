package guard

import "testing"

func TestImpl_dot4avx2(t *testing.T)      { Require_dot4avx2(t); Check_dot4avx2(t) }
func BenchmarkImpl_dot4avx2(b *testing.B) { Require_dot4avx2(b); Measure_dot4avx2(b) }

func TestImpl_dot4sse(t *testing.T)      { Require_dot4sse(t); Check_dot4sse(t) }
func BenchmarkImpl_dot4sse(b *testing.B) { Require_dot4sse(b); Measure_dot4sse(b) }
