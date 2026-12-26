package p751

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

func Check(t *testing.T) {
	t.Helper()
	for trial := 0; trial < 5; trial++ {
		var x0 Fp
		fill(&x0, trial+1)
		w0 := x0
		var x1 Fp
		fill(&x1, trial+2)
		w1 := x1
		cswapP751(&x0, &x1, uint8(1))
		reference(&w0, &w1, uint8(1))
		if x0 != w0 || x1 != w1 {
			t.Fatalf("reference mismatch for input %d", trial)
		}
	}
}
func Measure(b *testing.B) {
	b.ReportAllocs()
	var x0 Fp
	var x1 Fp
	trial := 1
	fill(&x0, trial+1)
	fill(&x1, trial+2)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		cswapP751(&x0, &x1, uint8(1))
	}
}
