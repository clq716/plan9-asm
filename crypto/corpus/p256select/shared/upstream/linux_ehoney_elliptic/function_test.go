//go:build amd64 || arm64

package elliptic

import "testing"

func sampleTable() (table [16 * 12]uint64) {
	for i := range table {
		table[i] = uint64(i + 1)
	}
	return
}

func TestImplementation(t *testing.T) {
	table := sampleTable()
	original := table
	for idx := 0; idx <= 16; idx++ {
		var want, got [12]uint64
		if idx > 0 {
			copy(want[:], original[(idx-1)*12:idx*12])
		}
		for j := range got {
			got[j] = ^uint64(0)
		}
		p256Select(got[:], table[:], idx)
		if got != want || original != table {
			t.Fatalf("index %d: got %x, want %x, table changed %t", idx, got, want, original != table)
		}
	}
}

func BenchmarkImplementation(b *testing.B) {
	table := sampleTable()
	var out [12]uint64
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		p256Select(out[:], table[:], i%16+1)
	}
}
