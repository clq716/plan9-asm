package keyset

import (
	"fmt"
	"testing"

	upstream "plan9asm/amd64_arm64_opt/Lookup/linux_asm/upstream"
	"plan9asm/amd64_arm64_opt/internal/check"
)

type optFn = func(keyset []byte, key []byte) int

var impls = []check.Impl[optFn]{
	{Name: "official", Fn: check.Cast[optFn](upstream.OfficialLookup)},
	{Name: "opt", Need: "sve", Fn: Lookup},
}

func ref(keyset, key []byte) int {
	n := len(keyset) / 16
	if len(key) > 16 {
		return n
	}
	var k [16]byte
	copy(k[:], key)
	for i := range n {
		if string(keyset[i*16:][:16]) == string(k[:]) {
			return i
		}
	}
	return n
}

func TestOpt(t *testing.T) {
	rec := check.Open(t)
	check.Each(t, impls, func(im check.Impl[optFn]) {
		rng := check.NewRand(1) // the same inputs for every implementation
		one := func(set, key []byte) {
			r := rec.Case(im.Name, fmt.Sprint("n", len(set)/16), set, key)
			got := im.Fn(set, key)
			if want := ref(set, key); got != want {
				t.Fatalf("%s %d keys, key %q: got %d want %d", im.Name, len(set)/16, key, got, want)
			}
			r.Out(got)
		}
		for n := 0; n <= 40; n++ {
			set := check.Place[byte](n, 16*n)
			keys := make([][]byte, n)
			for i := range keys { // many keys differ in one byte only
				k := make([]byte, 1+rng.IntN(16))
				for j := range k {
					k[j] = "ab"[min(1, rng.IntN(5))]
				}
				if rng.IntN(20) == 0 {
					k = k[:0]
				}
				keys[i] = k
				clear(set[16*i:][:16])
				copy(set[16*i:], k)
			}
			try := func(key []byte) {
				// at the end and the start of a page, and with a long capacity
				for k := range 2 {
					p := check.Place[byte](k, len(key))
					copy(p, key)
					one(set, p)
				}
				p := check.Off[byte](rng.IntN(64), 32)
				copy(p, key)
				one(set, p[:len(key)])
			}
			for i := range keys {
				try(keys[i])
				if len(keys[i]) > 0 { // one byte differs, or one byte less or more
					p := append([]byte(nil), keys[i]...)
					p[rng.IntN(len(p))] ^= 1 << rng.IntN(8)
					try(p)
					try(keys[i][:len(keys[i])-1])
					try(append(append([]byte(nil), keys[i]...), 'a'))
				}
			}
			try([]byte("not-a-key"))
			try([]byte("0123456789abcdef"))
			try([]byte("0123456789abcdefg"))
		}
	})
}

// The original version loads 16 bytes from address 0 in this case.
func TestNilKey(t *testing.T) {
	check.Each(t, impls[1:], func(im check.Impl[optFn]) {
		set := make([]byte, 5*16)
		set[0], set[16], set[32] = 'a', 'b', 'c'
		if got := im.Fn(set, nil); got != 3 {
			t.Fatalf("%s: got %d want 3", im.Name, got)
		}
	})
}

func BenchmarkOpt(b *testing.B) {
	names := []string{"id", "name", "email", "created_at", "updated_at", "status", "type", "value", "description", "url", "tags", "count",
		"owner", "parent_id", "version", "enabled", "timestamp", "message", "level", "source", "host", "port", "path", "method",
		"user_agent", "duration", "bytes_in", "bytes_out", "error", "trace_id", "span_id", "labels"}
	set := check.Off[byte](0, 16*len(names))
	clear(set)
	for i, s := range names {
		copy(set[16*i:], s)
	}
	order := make([][]byte, len(names))
	for i, s := range names {
		order[i] = []byte(s)
	}
	run := func(label string, n int, key string) {
		k := check.Off[byte](5, 24)[:len(key)]
		copy(k, key)
		check.Bench(b, impls, label, 0, func(fn optFn, N int) {
			for i := 0; i < N; i++ {
				fn(set[:n*16], k)
			}
		})
	}
	for _, n := range []int{4, 8, 16, 32} {
		run(fmt.Sprintf("%d keys/none", n), n, "not-a-key")
	}
	for _, i := range []int{0, 1, 3, 5, 9, 21, 31} {
		run(fmt.Sprintf("32 keys/at=%d", i), 32, names[i])
	}
	for _, n := range []int{6, 12, 32} { // objects with the same fields in the same order
		check.Bench(b, impls, fmt.Sprintf("%d keys/in order", n), 0, func(fn optFn, N int) {
			for i, k := 0, 0; i < N; i++ {
				fn(set[:n*16], order[k])
				if k++; k == n {
					k = 0
				}
			}
		})
	}
	for _, n := range []int{6, 12, 32} { // the fields of an object in random order
		rng := check.NewRand(3)
		keys := make([][]byte, 4096)
		for i := range keys {
			keys[i] = []byte(names[rng.IntN(n)])
		}
		check.Bench(b, impls, fmt.Sprintf("%d keys/random", n), 0, func(fn optFn, N int) {
			for i := 0; i < N; i++ {
				fn(set[:n*16], keys[i%4096])
			}
		})
	}
}
