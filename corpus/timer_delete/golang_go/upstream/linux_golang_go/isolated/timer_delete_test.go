package runtime

import "testing"

// Reference: raw timer_delete(2): deleting -1 (or 0, which is not a valid
// allocated id) must fail with a negative errno. Deleting a valid id is
// covered in the timer_create directory.
func TestTimerDeleteInvalid(t *testing.T) {
	if ret := timer_delete(-1); ret >= 0 {
		t.Fatalf("timer_delete(-1) = %d, want negative", ret)
	}
	if ret := timer_delete(0); ret >= 0 {
		t.Fatalf("timer_delete(0) = %d, want negative (no such timer)", ret)
	}
}

func BenchmarkTimerDelete(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		timer_delete(-1)
	}
}
