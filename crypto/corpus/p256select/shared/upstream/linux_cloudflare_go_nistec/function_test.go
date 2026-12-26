//go:build amd64 || arm64

package nistec

import "testing"

func sampleTable() (table p256Table) {
	for i := range table {
		for j := 0; j < 4; j++ {
			table[i].x[j] = uint64(100*i + j + 1)
			table[i].y[j] = uint64(100*i + j + 5)
			table[i].z[j] = uint64(100*i + j + 9)
		}
	}
	return
}

func TestImplementation(t *testing.T) {
	table := sampleTable()
	original := table
	for idx := 0; idx <= len(table); idx++ {
		var want P256Point
		if idx > 0 {
			want = original[idx-1]
		}
		got := original[idx%len(table)]
		p256Select(&got, &table, idx)
		if got != want || original != table {
			t.Fatalf("index %d: got %x, want %x, table changed %t", idx, got, want, original != table)
		}
	}
}

func BenchmarkImplementation(b *testing.B) {
	table := sampleTable()
	var out P256Point
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		p256Select(&out, &table, i%len(table)+1)
	}
}
