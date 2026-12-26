//go:build arm64 || plan9_record

package calc

import (
	"fmt"
	"math"
	"math/rand/v2"
	"testing"

	"plan9asm/internal/golden"
)

type portFn = func(
	dense []float32,
	signature uint64,
	norm2, epsilon float32,
	signatures []uint64,
	norms []float32,
	offsets []int32,
	indices []int32,
	values []float32,
	output []int32,
) int

type portData struct {
	dense            []float32
	signature        uint64
	norm2, epsilon   float32
	signatures       []uint64
	norms            []float32
	offsets, indices []int32
	values           []float32
}

// refDistance rounds every operation to float32 and adds even and odd entries
// separately.
func (d *portData) refDistance(i int) float32 {
	var sum [2]float32
	from, to := d.offsets[i], d.offsets[i+1]
	for k := from; k < to; k++ {
		p := float32(d.dense[d.indices[k]] * d.values[k])
		sum[(k-from)%2] += p
	}
	dot := sum[0] + sum[1]
	return float32(d.norm2+d.norms[i]) - float32(2*dot)
}

func (d *portData) refNeighbors() []int32 {
	out := []int32{}
	for i, s := range d.signatures {
		if s&d.signature != 0 && d.refDistance(i) <= d.epsilon {
			out = append(out, int32(i))
		}
	}
	return out
}

// portInput builds n sparse vectors with up to most entries each. share is the
// number of vectors in eight that have a signature bit in common.
func portInput(rng *rand.Rand, k, n, most, share int, special bool) *portData {
	d := &portData{
		dense:      golden.Place[float32](k, 1+rng.IntN(200)),
		signatures: golden.Place[uint64](k, n),
		norms:      golden.Place[float32](k+1, n),
		offsets:    golden.Place[int32](k, n+1),
	}
	at := rng.IntN(3)
	for i := range d.offsets {
		d.offsets[i] = int32(at)
		at += rng.IntN(most + 1)
	}
	total := int(d.offsets[n])
	d.indices, d.values = golden.Place[int32](k/2, total), golden.Place[float32](k+1, total)
	golden.FillF32(rng, d.dense, special)
	golden.FillF32(rng, d.values, special)
	golden.FillF32(rng, d.norms, special)
	for i := range d.indices {
		d.indices[i] = int32(rng.IntN(len(d.dense)))
	}
	d.signature = rng.Uint64() | 1<<rng.IntN(64)
	if k%2 == 0 {
		d.signature = 1 << rng.IntN(64)
	}
	for i := range d.signatures {
		d.signatures[i] = rng.Uint64() &^ d.signature
		if rng.IntN(8) < share {
			bit := rng.IntN(64)
			for d.signature>>bit&1 == 0 {
				bit = (bit + 1) % 64
			}
			d.signatures[i] |= 1 << bit
		}
	}
	d.norm2 = float32(rng.IntN(1000)) / 8
	// the distance of one vector as the limit: equality must match
	if n > 0 {
		d.epsilon = d.refDistance(rng.IntN(n))
	}
	return d
}

func TestPort(t *testing.T) {
	rec := golden.Open(t, "port")
	golden.Each(t, impls, func(im golden.Impl[portFn]) {
		rng := golden.NewRand(1)
		equal, matches := 0, 0
		for _, n := range golden.Lens(40, 63, 64, 65, 100, 128, 150) {
			for k := 0; k < 10; k++ {
				d := portInput(rng, k, n, []int{9, 3, 20, 9}[k%4], []int{8, 4, 1, 0, 6}[k%5], k >= 8)
				if k == 6 {
					d.epsilon = float32(math.Inf(1))
				} else if k == 5 {
					d.epsilon = float32(math.NaN())
				}
				want := d.refNeighbors()
				for _, i := range want {
					matches++
					if d.refDistance(int(i)) == d.epsilon {
						equal++
					}
				}
				out := golden.Place[int32](k, n)
				c := rec.Case(im.Name, fmt.Sprint("n", n), d.dense, d.signature, d.norm2, d.epsilon, d.signatures, d.norms, d.offsets, d.indices, d.values)
				got := im.Fn(d.dense, d.signature, d.norm2, d.epsilon, d.signatures, d.norms, d.offsets, d.indices, d.values, out)
				if got != len(want) {
					t.Fatalf("%s n=%d k=%d: got %d matches, want %d", im.Name, n, k, got, len(want))
				}
				// the elements after the matches are undefined
				if diff := golden.Diff(out[:got], want); diff != "" {
					t.Fatalf("%s n=%d k=%d: %s", im.Name, n, k, diff)
				}
				c.Out(got, out[:got])
			}
		}
		if !golden.Varied() && (equal < 50 || matches < 1000) {
			t.Fatalf("only %d of %d matches lie exactly on the limit", equal, matches)
		}
	})
}

var portSink int

func BenchmarkPort(b *testing.B) {
	for _, s := range []struct {
		label          string
		n, most, share int
	}{{"n=16", 16, 8, 4}, {"n=4096/none", 4096, 8, 0}, {"n=4096/half", 4096, 8, 4}, {"n=4096/all", 4096, 8, 8}, {"n=4096/long", 4096, 60, 4}} {
		rng := golden.NewRand(3)
		// one set of vectors compared with 64 different points, as DBSCAN does
		// it; every signature selects another subset
		base := portInput(rng, 0, s.n, s.most, 0, false)
		data := make([]*portData, 64)
		for i := range data {
			d := *base
			d.dense = make([]float32, 200)
			golden.FillF32(rng, d.dense, false)
			d.signature = 1 << i
			if s.share == 8 {
				d.signature = 1<<63 | 1<<i
			}
			d.epsilon = d.norm2
			data[i] = &d
		}
		for i := range base.signatures {
			switch base.signatures[i] = rng.Uint64(); s.share {
			case 0:
				base.signatures[i] = 0
			case 8:
				base.signatures[i] |= 1 << 63
			}
		}
		out := make([]int32, s.n)
		golden.Bench(b, impls, s.label, 8*s.n, func(fn portFn, N int) {
			for i := 0; i < N; i++ {
				d := data[i%len(data)]
				portSink += fn(d.dense, d.signature, d.norm2, d.epsilon, d.signatures, d.norms, d.offsets, d.indices, d.values, out)
			}
		})
		golden.Ref(b, "go", s.label, 8*s.n, func(N int) {
			for i := 0; i < N; i++ {
				portSink += portPlain(data[i%len(data)], out)
			}
		})
	}
}

func portPlain(d *portData, out []int32) int {
	count := 0
	for i, s := range d.signatures {
		if s&d.signature == 0 {
			continue
		}
		var sum, other float32 // of this entry and of the one after it, in turn
		for k := d.offsets[i]; k < d.offsets[i+1]; k++ {
			sum, other = other, sum+float32(d.dense[d.indices[k]]*d.values[k])
		}
		if float32(d.norm2+d.norms[i])-float32(2*(sum+other)) <= d.epsilon {
			out[count] = int32(i)
			count++
		}
	}
	return count
}
