package bn256

import "testing"
import "reflect"

// Give the same small nonzero inputs to the archived symbol and original pure Go code.
func fill(p any, seed int) {
	var initValue func(reflect.Value)
	initValue = func(v reflect.Value) {
		switch v.Kind() {
		case reflect.Array:
			if v.Len() > 0 {
				initValue(v.Index(0))
			}
		case reflect.Struct:
			for i := 0; i < v.NumField(); i++ {
				initValue(v.Field(i))
			}
		case reflect.Uint8, reflect.Uint32, reflect.Uint64:
			if v.CanSet() {
				v.SetUint(uint64(seed))
			}
		}
	}
	initValue(reflect.ValueOf(p).Elem())
}

var supportADX bool

func Check(t *testing.T) {
	t.Helper()
	for trial := 0; trial < 5; trial++ {
		var x0 gfP
		w0 := x0
		var x1 gfP
		fill(&x1, trial+2)
		w1 := x1
		var x2 gfP
		fill(&x2, trial+3)
		w2 := x2
		gfpMul(&x0, &x1, &x2)
		reference(&w0, &w1, &w2)
		if x0 != w0 || x1 != w1 || x2 != w2 {
			t.Fatalf("reference mismatch for input %d", trial)
		}
	}
}
func Measure(b *testing.B) {
	b.ReportAllocs()
	var x0 gfP
	var x1 gfP
	var x2 gfP
	trial := 1
	fill(&x1, trial+2)
	fill(&x2, trial+3)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		gfpMul(&x0, &x1, &x2)
	}
}
