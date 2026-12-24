//go:build gc && (linux || darwin) && (amd64 || arm64)

package goroutineid

import (
	"slices"
	"sync"
)

const (
	slowOffset = 1
	offsetBias = 2
)

// probeScanLimit bounds the scan to the first words of the record, which is larger than any word it reads.
const probeScanLimit = 256

// proofGoroutines is how many distinct goroutines must agree with their stack headers before an offset is trusted. The runtime
// never reuses a goroutine ID, so their IDs are distinct, and a word that equals the ID on all of them is the ID: a word that
// only coincides with an ID on a few goroutines is ruled out by the others.
const proofGoroutines = 17

// offsetProof narrows the offsets of the record whose word equals the calling goroutine's stack-header ID, one distinct goroutine
// at a time. The zero value scans the first probeScanLimit bytes.
type offsetProof struct {
	mu sync.Mutex
	// words is how many words of the record the scan covers; zero means probeScanLimit/8.
	words    int
	ruledOut []bool
	seen     [proofGoroutines]uint64
	n        int
	decided  int64
}

// observe narrows the candidates with the calling goroutine, whose stack-header ID is id; read loads the word at an offset of the
// calling goroutine's record. It returns 0 until proofGoroutines distinct goroutines have been observed, then the offset plus
// offsetBias when exactly one word equalled the ID on every one of them, and slowOffset otherwise. A goroutine observed before
// changes nothing.
func (p *offsetProof) observe(id uint64, read func(offset uintptr) uint64) int64 {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.decided != 0 || slices.Contains(p.seen[:p.n], id) {
		return p.decided
	}
	if p.ruledOut == nil {
		words := p.words
		if words == 0 {
			words = probeScanLimit / 8
		}
		p.ruledOut = make([]bool, words)
	}
	left := 0
	for i := range p.ruledOut {
		if !p.ruledOut[i] && read(uintptr(i*8)) != id {
			p.ruledOut[i] = true
		}
		if !p.ruledOut[i] {
			left++
		}
	}
	p.seen[p.n] = id
	p.n++
	switch {
	case left == 0:
		p.decided = slowOffset
	case p.n == proofGoroutines:
		p.decided = slowOffset
		if left == 1 {
			p.decided = int64(slices.Index(p.ruledOut, false)*8) + offsetBias
		}
	}
	return p.decided
}
