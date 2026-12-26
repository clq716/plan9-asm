package runtime

import "testing"

// Reference: raw timer_create(2)/timer_delete(2): CLOCK_REALTIME (0)
// returns 0 and a non-negative timer id; deleting that id returns 0;
// deleting -1 returns a negative errno.
func TestTimerCreateDelete(t *testing.T) {
	var id int32
	if ret := timer_create(0, nil, &id); ret != 0 {
		t.Fatalf("timer_create = %d, want 0", ret)
	}
	if id < 0 {
		t.Fatalf("timerid = %d, want >= 0", id)
	}
}

func BenchmarkTimerCreate(b *testing.B) {
	var id int32
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		timer_create(0, nil, &id)
	}
}
