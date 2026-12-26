// Package golden checks an arm64 port against results recorded from the
// original amd64 assembly.
//
// The same test file is compiled for both machines. On amd64 it runs every
// dispatch path of the original assembly and, with -golden.write, records one
// digest line per input group in testdata/<name>.golden. On arm64 it generates
// the same inputs again and compares its own results with that file. The input
// digest tells a wrong generator apart from a wrong implementation.
package golden

import (
	"bufio"
	"crypto/sha256"
	"flag"
	"fmt"
	"hash"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"unsafe"
)

var (
	writeDir = flag.String("golden.write", "", "record the results of this machine in this directory")
	seedPlus = flag.Uint64("golden.seed", 0, "generate other inputs; the results must then be recorded on both machines")
)

// Impl is one implementation under test.
type Impl[F any] struct {
	Name   string // "sse2", "avx2", "neon", "sve", ...
	Need   string // CPU flags as spelled in /proc/cpuinfo, separated by spaces
	Enable func() // sets the dispatch switches the assembly reads, may be nil
	Fn     F
}

// Each runs f once per implementation this CPU supports, and skips the test if
// it supports none of them.
func Each[F any](tb testing.TB, impls []Impl[F], f func(im Impl[F])) {
	tb.Helper()
	ran, lacks := false, ""
	for _, im := range impls {
		if miss := missing(im.Need); miss != "" {
			tb.Logf("PATH %s skipped, CPU lacks %s", im.Name, miss)
			lacks = miss
			continue
		}
		if im.Enable != nil {
			im.Enable()
		}
		tb.Logf("PATH %s ran", im.Name)
		ran = true
		f(im)
	}
	if !ran && lacks != "" {
		tb.Skipf("this CPU lacks %s", lacks)
	}
}

// Require skips a test that calls the implementations without Each if the CPU
// lacks something that one of them needs.
func Require[F any](tb testing.TB, impls []Impl[F]) {
	tb.Helper()
	for _, im := range impls {
		if miss := missing(im.Need); miss != "" {
			tb.Skipf("this CPU lacks %s", miss)
		}
	}
}

// Has reports whether the CPU has all the given /proc/cpuinfo flags.
func Has(flags string) bool { return missing(flags) == "" }

var cpuFlags map[string]bool

func missing(need string) string {
	if cpuFlags == nil {
		cpuFlags = map[string]bool{}
		info, _ := os.ReadFile("/proc/cpuinfo")
		for _, line := range strings.Split(string(info), "\n") {
			if k, v, ok := strings.Cut(line, ":"); ok && (strings.HasPrefix(k, "flags") || strings.HasPrefix(k, "Features")) {
				for _, f := range strings.Fields(v) {
					cpuFlags[f] = true
				}
				break
			}
		}
	}
	for _, f := range strings.Fields(need) {
		if !cpuFlags[f] {
			return f
		}
	}
	return ""
}

type digest struct {
	in, out hash.Hash
	n, outs int
}

// Recorder collects digests per implementation and input group.
type Recorder struct {
	t      testing.TB
	name   string
	groups []string
	impls  []string
	acc    map[string]map[string]*digest
	worst  float64
}

// Open starts a recording that is written or compared when the test ends.
func Open(t testing.TB, name string) *Recorder {
	r := &Recorder{t: t, name: name, acc: map[string]map[string]*digest{}}
	t.Cleanup(r.close)
	return r
}

// Case is one call of the implementation.
type Case struct {
	r     *Recorder
	d     *digest
	where string
	in    []any
	sums  [][sha256.Size]byte
}

// Case hashes the inputs. Call it after they are generated and before the
// implementation runs. Pass slices, pointers to arrays or structs, strings and
// scalars. Use a group such as "n17" to keep about 20 to 200 groups per test.
func (r *Recorder) Case(impl, group string, in ...any) *Case {
	g := r.acc[group]
	if g == nil {
		g = map[string]*digest{}
		r.acc[group] = g
		r.groups = append(r.groups, group)
	}
	d := g[impl]
	if d == nil {
		d = &digest{in: sha256.New(), out: sha256.New()}
		g[impl] = d
		known := false
		for _, s := range r.impls {
			known = known || s == impl
		}
		if !known {
			r.impls = append(r.impls, impl)
		}
	}
	c := &Case{r: r, d: d, where: impl + " " + group, in: in}
	for _, p := range in {
		s := sha256.Sum256(canon(p))
		c.sums = append(c.sums, s)
		d.in.Write(s[:])
	}
	d.n++
	scrub()
	return c
}

// Out hashes every observable output: return values and all memory the function
// may write. It also fails if an input that is not listed here was modified.
func (c *Case) Out(out ...any) {
	c.r.t.Helper()
	for _, p := range out {
		s := sha256.Sum256(canon(p))
		c.d.out.Write(s[:])
		c.d.outs++
	}
	c.unchanged(out)
}

// Near is Out for results that may differ in rounding, such as reordered sums:
// got must be within bound of want, and only the inputs are recorded. Take want
// from an exact or higher-precision reference, not from the amd64 result.
func (c *Case) Near(got, want, bound float64) {
	c.r.t.Helper()
	c.unchanged(nil)
	switch {
	case got == want, math.IsNaN(got) && math.IsNaN(want):
	case math.Abs(got-want) <= bound:
		c.r.worst = max(c.r.worst, math.Abs(got-want)/bound)
	default:
		c.r.t.Errorf("%s: got %v want %v, difference %.3g exceeds bound %.3g", c.where, got, want, math.Abs(got-want), bound)
	}
}

func (c *Case) unchanged(out []any) {
	c.r.t.Helper()
	for i, p := range c.in {
		lo, hi := span(p)
		written := false
		for _, o := range out {
			a, b := span(o)
			written = written || lo < b && a < hi
		}
		if !written && sha256.Sum256(canon(p)) != c.sums[i] {
			c.r.t.Fatalf("%s: input %d was modified", c.where, i)
		}
	}
}

func (r *Recorder) close() {
	checkCanaries(r.t)
	if r.t.Failed() || r.t.Skipped() {
		return
	}
	var lines []string
	cases := 0
	for _, g := range r.groups {
		first := ""
		for _, im := range r.impls {
			d := r.acc[g][im]
			if d == nil {
				r.t.Errorf("group %s was not run by %s", g, im)
				continue
			}
			out := "~"
			if d.outs > 0 {
				out = fmt.Sprintf("%.8x", d.out.Sum(nil)[:8])
			}
			line := fmt.Sprintf("%s\t%d\t%.8x\t%s", g, d.n, d.in.Sum(nil)[:8], out)
			if first == "" {
				first = line
				cases += d.n
			} else if line != first {
				r.t.Errorf("implementations disagree in group %s:\n  %s\n  %s %s", g, first, im, line)
			}
		}
		lines = append(lines, first)
	}
	r.t.Logf("GOLDEN %s arch=%s impls=%s groups=%d cases=%d worst=%.3f", r.name, runtime.GOARCH, strings.Join(r.impls, ","), len(lines), cases, r.worst)
	if r.t.Failed() {
		return
	}
	if len(lines) == 0 {
		r.t.Errorf("no implementation ran")
		return
	}
	file := r.name + ".golden"
	if *writeDir != "" {
		text := "# group, cases, input digest, output digest; recorded from the original assembly on " + runtime.GOARCH + "\n" + strings.Join(lines, "\n") + "\n"
		if err := os.WriteFile(filepath.Join(*writeDir, file), []byte(text), 0o644); err != nil {
			r.t.Fatal(err)
		}
		return
	}
	f, err := os.Open(filepath.Join("testdata", file))
	if err != nil {
		r.t.Fatalf("no recorded amd64 results: %v", err)
	}
	defer f.Close()
	var want []string
	for s := bufio.NewScanner(f); s.Scan(); {
		if !strings.HasPrefix(s.Text(), "#") {
			want = append(want, s.Text())
		}
	}
	if len(want) != len(lines) {
		r.t.Errorf("%d groups generated, %d recorded", len(lines), len(want))
		return
	}
	bad := 0
	for i := range want {
		if want[i] == lines[i] {
			continue
		}
		w, l := strings.Split(want[i], "\t"), strings.Split(lines[i], "\t")
		kind := "OUTPUT differs from the amd64 original"
		if len(w) != 4 || w[0] != l[0] || w[1] != l[1] || w[2] != l[2] {
			kind = "INPUT differs between the machines (generator bug, for example fused floating point)"
		}
		if bad++; bad <= 5 {
			r.t.Errorf("%s: %s\n  amd64 %s\n  here  %s", r.name, kind, want[i], lines[i])
		}
	}
}

// canon returns the bytes of v with every NaN replaced by one bit pattern.
func canon(v any) []byte {
	switch x := v.(type) {
	case nil:
		return nil
	case float32:
		return canon([]float32{x})
	case float64:
		return canon([]float64{x})
	case []float32:
		c := make([]uint32, len(x)+1)
		c[0] = uint32(len(x))
		for i, f := range x {
			c[i+1] = math.Float32bits(f)
			if f != f {
				c[i+1] = 0x7fc00000
			}
		}
		return bytesOf(unsafe.Pointer(&c[0]), len(c)*4)
	case []float64:
		c := make([]uint64, len(x)+1)
		c[0] = uint64(len(x))
		for i, f := range x {
			c[i+1] = math.Float64bits(f)
			if f != f {
				c[i+1] = 0x7ff8000000000000
			}
		}
		return bytesOf(unsafe.Pointer(&c[0]), len(c)*8)
	case string:
		return []byte(x)
	case bool: // a result byte other than 0 and 1 counts as a third value
		if b := *(*uint8)(unsafe.Pointer(&x)); b > 1 {
			return []byte(fmt.Sprint("invalid bool ", b))
		}
	}
	rv := reflect.ValueOf(v)
	switch rv.Kind() {
	case reflect.Slice:
		switch rv.Type().Elem().Kind() {
		case reflect.Slice, reflect.String, reflect.Pointer:
			b := []byte(fmt.Sprint(rv.Len(), ":"))
			for i := 0; i < rv.Len(); i++ {
				e := canon(rv.Index(i).Interface())
				b = append(append(b, fmt.Sprint(len(e), ":")...), e...)
			}
			return b
		}
		noPointers(rv.Type().Elem())
		return bytesOf(rv.UnsafePointer(), rv.Len()*int(rv.Type().Elem().Size()))
	case reflect.Pointer:
		if rv.IsNil() {
			return []byte("nil")
		}
		noPointers(rv.Type().Elem())
		return bytesOf(rv.UnsafePointer(), int(rv.Type().Elem().Size()))
	case reflect.Bool, reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return []byte(fmt.Sprint(v))
	case reflect.Array, reflect.Struct:
		noPointers(rv.Type())
		p := reflect.New(rv.Type())
		p.Elem().Set(rv)
		return bytesOf(p.UnsafePointer(), int(rv.Type().Size()))
	}
	panic(fmt.Sprintf("golden: unsupported type %T", v))
}

// noPointers rejects types whose raw bytes contain addresses.
func noPointers(t reflect.Type) {
	switch t.Kind() {
	case reflect.Array:
		noPointers(t.Elem())
	case reflect.Struct:
		for i := 0; i < t.NumField(); i++ {
			noPointers(t.Field(i).Type)
		}
	case reflect.Slice, reflect.String, reflect.Pointer, reflect.Map, reflect.Func, reflect.Interface, reflect.Chan, reflect.UnsafePointer:
		panic("golden: " + t.String() + " holds an address, pass its fields or elements instead")
	}
}

func bytesOf(p unsafe.Pointer, n int) []byte {
	if n == 0 {
		return nil
	}
	return unsafe.Slice((*byte)(p), n)
}

func span(v any) (lo, hi uintptr) {
	rv := reflect.ValueOf(v)
	switch rv.Kind() {
	case reflect.Slice:
		lo = uintptr(rv.UnsafePointer())
		return lo, lo + uintptr(rv.Len())*rv.Type().Elem().Size()
	case reflect.Pointer:
		lo = uintptr(rv.UnsafePointer())
		return lo, lo + rv.Type().Elem().Size()
	}
	return 0, 0
}

// Diff describes the first difference between two slices, or returns "".
// NaNs compare equal, zeros of different sign do not.
func Diff[T comparable](got, want []T) string {
	if len(got) != len(want) {
		return fmt.Sprintf("length %d, want %d", len(got), len(want))
	}
	for i := range got {
		if !Same(got[i], want[i]) {
			return fmt.Sprintf("index %d of %d: got %v want %v", i, len(got), got[i], want[i])
		}
	}
	return ""
}

// Same compares two values bit by bit, treating all NaNs as equal.
func Same[T comparable](a, b T) bool {
	switch x := any(a).(type) {
	case float32:
		y := any(b).(float32)
		return math.Float32bits(x) == math.Float32bits(y) || x != x && y != y
	case float64:
		y := any(b).(float64)
		return math.Float64bits(x) == math.Float64bits(y) || x != x && y != y
	}
	return a == b
}

// Lens returns 0..max followed by the extra lengths.
func Lens(max int, extra ...int) []int {
	var n []int
	for i := 0; i <= max; i++ {
		n = append(n, i)
	}
	return append(n, extra...)
}

// NewRand returns a generator that is identical on both machines.
func NewRand(seed uint64) *rand.Rand {
	return rand.New(rand.NewPCG(seed, 0x9e3779b97f4a7c15*(1+2**seedPlus)))
}

// Varied reports whether the tests run with other random inputs than the recorded
// ones. Assertions that a rare case was reached hold only if it returns false.
func Varied() bool { return *seedPlus != 0 }

// Int is any integer type.
type Int interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 | ~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uintptr
}

// Fill sets s to random bits. Do not use it for floats, bools or pointers.
func Fill[T Int](r *rand.Rand, s []T) {
	for i := range s {
		s[i] = T(r.Uint64())
	}
}

// FillEdge mixes random bits with zero, small values and the extremes of T.
func FillEdge[T Int](r *rand.Rand, s []T) {
	var zero T
	bits := uint(unsafe.Sizeof(zero)) * 8
	for i := range s {
		switch r.Uint32() % 8 {
		case 0:
			s[i] = 0
		case 1:
			s[i] = zero - 1 // -1 or the unsigned maximum
		case 2:
			s[i] = T(uint64(1) << (bits - 1)) // signed minimum
		case 3:
			s[i] = T(uint64(1)<<(bits-1) - 1) // signed maximum
		case 4:
			s[i] = T(r.Uint64() % 8)
		default:
			s[i] = T(r.Uint64())
		}
	}
}

// FillF32 builds floats from their bits, so both machines get the same values.
// Exponents span 2^-12 to 2^12. With special, zeros of both signs, infinities,
// NaN, subnormals and the largest finite values are mixed in.
func FillF32(r *rand.Rand, s []float32, special bool) {
	for i := range s {
		u := r.Uint64()
		b := uint32(u)&0x807fffff | (115+uint32(u>>32)%24)<<23
		if special && u>>60 < 6 {
			b = [...]uint32{0, 1 << 31, 0x7f800000, 0xff800000, 0x7fc00000, 1, 0x80000001, 0x007fffff, 0x00800000, 0x7f7fffff, 0xff7fffff, 0x3f800000}[u>>40%12]
		}
		s[i] = math.Float32frombits(b)
	}
}

// FillF64 is FillF32 for float64.
func FillF64(r *rand.Rand, s []float64, special bool) {
	for i := range s {
		u, k := r.Uint64(), r.Uint64()
		b := u&(1<<63|1<<52-1) | (1011+k%24)<<52
		if special && k>>60 < 6 {
			b = [...]uint64{0, 1 << 63, 0x7ff0000000000000, 0xfff0000000000000, 0x7ff8000000000000, 1, 1<<63 | 1, 1<<52 - 1, 1 << 52, 0x7fefffffffffffff, 0xffefffffffffffff, 0x3ff0000000000000}[k>>40%12]
		}
		s[i] = math.Float64frombits(b)
	}
}

// Between returns a value in [lo, hi) without fused arithmetic.
func Between(r *rand.Rand, lo, hi float64) float64 {
	u := float64(r.Uint64()>>12) / (1 << 52)
	return lo + float64(u*float64(hi-lo))
}

// Bench runs one benchmark per implementation, named asm:<impl>/<label>.
// The loop of N calls is written by the caller so that nothing else is timed.
func Bench[F any](b *testing.B, impls []Impl[F], label string, bytes int, run func(fn F, N int)) {
	for _, im := range impls {
		if missing(im.Need) != "" {
			continue
		}
		b.Run("asm:"+im.Name+"/"+label, func(b *testing.B) {
			if im.Enable != nil {
				im.Enable()
			}
			timed(b, bytes, func() { run(im.Fn, b.N) })
		})
	}
}

// Ref benchmarks a baseline: who is "go" for the reference, "std" for the
// standard library, or "asm:other" for an existing arm64 implementation.
func Ref(b *testing.B, who, label string, bytes int, run func(N int)) {
	b.Run(who+"/"+label, func(b *testing.B) {
		timed(b, bytes, func() { run(b.N) })
	})
}

// timed also reports the clock measured around the run, because the 920B
// virtual machines change it by about 10% from time to time.
func timed(b *testing.B, bytes int, run func()) {
	b.SetBytes(int64(bytes))
	before := clockGHz()
	b.ResetTimer()
	run()
	b.StopTimer()
	if g := (before + clockGHz()) / 2; g > 0 {
		b.ReportMetric(g, "GHz")
	}
}
