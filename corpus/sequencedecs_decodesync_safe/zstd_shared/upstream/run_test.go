//go:build ignore

// Single entry point for this function directory. Explicit file-list mode:
//
//	go test -count=1 -v run_test.go
//	go test -count=1 -run '^$' -bench=. -benchmem -benchtime=1x run_test.go
//	go test -count=3 -run '^$' -bench=. -benchmem -benchtime=1s run_test.go
//
// The parent only dispatches standard "go test" subprocesses to the packages
// listed in targets, verifies go list SFiles/GoFiles and the selected test and
// benchmark results, and exits non-zero on child failure, timeout, missing
// target or an empty selection. It declares no placeholder benchmarks.
package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"testing"
	"time"
)

type target struct {
	ID           string
	Arch         string
	WorkDir      string
	SFiles       []string
	AbsentSFiles []string
	GoFiles      []string
	Test         string
	Bench        string
}

var targets = []target{
	{
		ID: "v_0d4f2c6f3317980c", Arch: "amd64", WorkDir: "linux_buildkit_and_2_more",
		SFiles: []string{"sequenceDecs_decodeSync_safe_amd64.s", "sequenceDecs_decodeSync_safe_bmi2_amd64.s"}, AbsentSFiles: []string{}, GoFiles: []string{"interface_sequenceDecs_decodeSync_safe_amd64.go", "interface_sequenceDecs_decodeSync_safe_bmi2_amd64.go", "support_zstd.go"},
		Test: "TestSequenceDecsDecodeSyncSafeAmd64", Bench: "BenchmarkSequenceDecsDecodeSyncSafeAmd64",
	},
	{
		ID: "v_0d4f2c6f3317980c", Arch: "arm64", WorkDir: "linux_buildkit_and_2_more",
		SFiles: []string{"sequenceDecs_decodeSync_safe_arm64.s"}, AbsentSFiles: []string{}, GoFiles: []string{"interface_sequenceDecs_decodeSync_safe_arm64.go", "support_zstd.go"},
		Test: "TestSequenceDecsDecodeSyncSafeArm64", Bench: "BenchmarkSequenceDecsDecodeSyncSafeArm64",
	},
	{
		ID: "v_31a37a92314fe633", Arch: "amd64", WorkDir: "linux_buildkit_and_2_more",
		SFiles: []string{"sequenceDecs_decodeSync_safe_amd64.s", "sequenceDecs_decodeSync_safe_bmi2_amd64.s"}, AbsentSFiles: []string{}, GoFiles: []string{"interface_sequenceDecs_decodeSync_safe_amd64.go", "interface_sequenceDecs_decodeSync_safe_bmi2_amd64.go", "support_zstd.go"},
		Test: "TestSequenceDecsDecodeSyncSafeBmi2", Bench: "BenchmarkSequenceDecsDecodeSyncSafeBmi2",
	},
	{
		ID: "v_31a37a92314fe633", Arch: "arm64", WorkDir: "linux_buildkit_and_2_more",
		SFiles: []string{"sequenceDecs_decodeSync_safe_arm64.s"}, AbsentSFiles: []string{}, GoFiles: []string{"interface_sequenceDecs_decodeSync_safe_arm64.go", "support_zstd.go"},
		Test: "TestSequenceDecsDecodeSyncSafeArm64", Bench: "BenchmarkSequenceDecsDecodeSyncSafeArm64",
	},
	{
		ID: "v_4de1f1cbb95307bb", Arch: "amd64", WorkDir: "linux_buildah_and_skycoin",
		SFiles: []string{"sequenceDecs_decodeSync_safe_amd64.s", "sequenceDecs_decodeSync_safe_bmi2_amd64.s"}, AbsentSFiles: []string{}, GoFiles: []string{"interface_sequenceDecs_decodeSync_safe_amd64.go", "interface_sequenceDecs_decodeSync_safe_bmi2_amd64.go", "support_zstd.go"},
		Test: "TestSequenceDecsDecodeSyncSafeAmd64", Bench: "BenchmarkSequenceDecsDecodeSyncSafeAmd64",
	},
	{
		ID: "v_4de1f1cbb95307bb", Arch: "arm64", WorkDir: "linux_buildah_and_skycoin",
		SFiles: []string{"sequenceDecs_decodeSync_safe_arm64.s"}, AbsentSFiles: []string{}, GoFiles: []string{"interface_sequenceDecs_decodeSync_safe_arm64.go", "support_zstd.go"},
		Test: "TestSequenceDecsDecodeSyncSafeArm64", Bench: "BenchmarkSequenceDecsDecodeSyncSafeArm64",
	},
	{
		ID: "v_da000eac9686d97c", Arch: "amd64", WorkDir: "linux_buildah_and_skycoin",
		SFiles: []string{"sequenceDecs_decodeSync_safe_amd64.s", "sequenceDecs_decodeSync_safe_bmi2_amd64.s"}, AbsentSFiles: []string{}, GoFiles: []string{"interface_sequenceDecs_decodeSync_safe_amd64.go", "interface_sequenceDecs_decodeSync_safe_bmi2_amd64.go", "support_zstd.go"},
		Test: "TestSequenceDecsDecodeSyncSafeBmi2", Bench: "BenchmarkSequenceDecsDecodeSyncSafeBmi2",
	},
	{
		ID: "v_da000eac9686d97c", Arch: "arm64", WorkDir: "linux_buildah_and_skycoin",
		SFiles: []string{"sequenceDecs_decodeSync_safe_arm64.s"}, AbsentSFiles: []string{}, GoFiles: []string{"interface_sequenceDecs_decodeSync_safe_arm64.go", "support_zstd.go"},
		Test: "TestSequenceDecsDecodeSyncSafeArm64", Bench: "BenchmarkSequenceDecsDecodeSyncSafeArm64",
	},
	{
		ID: "v_f35fcda6e516bf7d", Arch: "amd64", WorkDir: "linux_compress",
		SFiles: []string{"sequenceDecs_decodeSync_safe_amd64.s", "sequenceDecs_decodeSync_safe_bmi2_amd64.s"}, AbsentSFiles: []string{}, GoFiles: []string{"interface_sequenceDecs_decodeSync_safe_amd64.go", "interface_sequenceDecs_decodeSync_safe_bmi2_amd64.go", "support_zstd.go"},
		Test: "TestSequenceDecsDecodeSyncSafeAmd64", Bench: "BenchmarkSequenceDecsDecodeSyncSafeAmd64",
	},
	{
		ID: "v_f35fcda6e516bf7d", Arch: "arm64", WorkDir: "linux_compress",
		SFiles: []string{"sequenceDecs_decodeSync_safe_arm64.s"}, AbsentSFiles: []string{}, GoFiles: []string{"interface_sequenceDecs_decodeSync_safe_arm64.go", "support_zstd.go"},
		Test: "TestSequenceDecsDecodeSyncSafeArm64", Bench: "BenchmarkSequenceDecsDecodeSyncSafeArm64",
	},
	{
		ID: "v_223b1ea54b34aa9a", Arch: "amd64", WorkDir: "linux_compress",
		SFiles: []string{"sequenceDecs_decodeSync_safe_amd64.s", "sequenceDecs_decodeSync_safe_bmi2_amd64.s"}, AbsentSFiles: []string{}, GoFiles: []string{"interface_sequenceDecs_decodeSync_safe_amd64.go", "interface_sequenceDecs_decodeSync_safe_bmi2_amd64.go", "support_zstd.go"},
		Test: "TestSequenceDecsDecodeSyncSafeBmi2", Bench: "BenchmarkSequenceDecsDecodeSyncSafeBmi2",
	},
	{
		ID: "v_223b1ea54b34aa9a", Arch: "arm64", WorkDir: "linux_compress",
		SFiles: []string{"sequenceDecs_decodeSync_safe_arm64.s"}, AbsentSFiles: []string{}, GoFiles: []string{"interface_sequenceDecs_decodeSync_safe_arm64.go", "support_zstd.go"},
		Test: "TestSequenceDecsDecodeSyncSafeArm64", Bench: "BenchmarkSequenceDecsDecodeSyncSafeArm64",
	},
	{
		ID: "v_2d57731b3a446d8a", Arch: "amd64", WorkDir: "linux_psiphon_tunnel_core",
		SFiles: []string{"sequenceDecs_decodeSync_safe_amd64.s", "sequenceDecs_decodeSync_safe_bmi2_amd64.s"}, AbsentSFiles: []string{}, GoFiles: []string{"interface_sequenceDecs_decodeSync_safe_amd64.go", "interface_sequenceDecs_decodeSync_safe_bmi2_amd64.go", "support_zstd.go"},
		Test: "TestSequenceDecsDecodeSyncSafeAmd64", Bench: "BenchmarkSequenceDecsDecodeSyncSafeAmd64",
	},
	{
		ID: "v_2d57731b3a446d8a", Arch: "arm64", WorkDir: "linux_psiphon_tunnel_core",
		SFiles: []string{"sequenceDecs_decodeSync_safe_arm64.s"}, AbsentSFiles: []string{}, GoFiles: []string{"interface_sequenceDecs_decodeSync_safe_arm64.go", "support_zstd.go"},
		Test: "TestSequenceDecsDecodeSyncSafeArm64", Bench: "BenchmarkSequenceDecsDecodeSyncSafeArm64",
	},
	{
		ID: "v_c4655a6a3876cc78", Arch: "amd64", WorkDir: "linux_psiphon_tunnel_core",
		SFiles: []string{"sequenceDecs_decodeSync_safe_amd64.s", "sequenceDecs_decodeSync_safe_bmi2_amd64.s"}, AbsentSFiles: []string{}, GoFiles: []string{"interface_sequenceDecs_decodeSync_safe_amd64.go", "interface_sequenceDecs_decodeSync_safe_bmi2_amd64.go", "support_zstd.go"},
		Test: "TestSequenceDecsDecodeSyncSafeBmi2", Bench: "BenchmarkSequenceDecsDecodeSyncSafeBmi2",
	},
	{
		ID: "v_c4655a6a3876cc78", Arch: "arm64", WorkDir: "linux_psiphon_tunnel_core",
		SFiles: []string{"sequenceDecs_decodeSync_safe_arm64.s"}, AbsentSFiles: []string{}, GoFiles: []string{"interface_sequenceDecs_decodeSync_safe_arm64.go", "support_zstd.go"},
		Test: "TestSequenceDecsDecodeSyncSafeArm64", Bench: "BenchmarkSequenceDecsDecodeSyncSafeArm64",
	},
}

type testEvent struct {
	Action string
	Test   string
	Output string
}

type listPkg struct {
	Dir        string
	ImportPath string
	SFiles     []string
	GoFiles    []string
	Error      *struct{ Err string }
}

func TestMain(m *testing.M) {
	flag.Parse()
	os.Exit(run())
}

func run() int {
	goos, goarch := runtime.GOOS, runtime.GOARCH
	var mine []target
	for _, t := range targets {
		if t.Arch == goarch {
			mine = append(mine, t)
		}
	}
	if goos != "linux" || len(mine) == 0 {
		fmt.Fprintf(os.Stderr, "FAIL: no targets for %s/%s in this manifest\n", goos, goarch)
		return 1
	}

	set := map[string]string{}
	flag.Visit(func(f *flag.Flag) { set[f.Name] = f.Value.String() })
	runVal, runSet := set["test.run"], false
	if _, ok := set["test.run"]; ok {
		runSet = true
	}
	benchVal, benchSet := set["test.bench"], false
	if _, ok := set["test.bench"]; ok {
		benchSet = true
	}
	if !runSet {
		runVal = ""
	}
	if !benchSet {
		benchVal = ""
	}
	runRe, err := regexp.Compile(runVal)
	if err != nil {
		fmt.Fprintf(os.Stderr, "FAIL: bad -run regexp %q: %v\n", runVal, err)
		return 1
	}
	benchRe, err := regexp.Compile(benchVal)
	if err != nil {
		fmt.Fprintf(os.Stderr, "FAIL: bad -bench regexp %q: %v\n", benchVal, err)
		return 1
	}

	count := "1"
	if v, ok := set["test.count"]; ok {
		count = v
	}
	timeout := 10 * time.Minute
	if v, ok := set["test.timeout"]; ok {
		if d, err := time.ParseDuration(v); err == nil && d > 0 {
			timeout = d
		}
	}

	type item struct {
		t    target
		test bool
		bench bool
	}
	groups := map[string][]item{}
	var workdirs []string
	totalSelected := 0
	for _, t := range mine {
		it := item{t: t}
		if runRe.MatchString(t.Test) {
			it.test = true
		}
		if benchSet && benchVal != "" && benchRe.MatchString(t.Bench) {
			it.bench = true
		}
		if !it.test && !it.bench {
			continue
		}
		totalSelected++
		if _, ok := groups[t.WorkDir]; !ok {
			workdirs = append(workdirs, t.WorkDir)
		}
		groups[t.WorkDir] = append(groups[t.WorkDir], it)
	}
	if totalSelected == 0 {
		fmt.Fprintf(os.Stderr, "FAIL: no target tests or benchmarks selected (-run=%q -bench=%q, arch=%s)\n", runVal, benchVal, goarch)
		return 1
	}
	sort.Strings(workdirs)

	status := 0
	for _, wd := range workdirs {
		items := groups[wd]
		fmt.Printf("== %s ==\n", wd)
		if err := checkList(wd, mineInDir(mine, wd)); err != nil {
			fmt.Fprintf(os.Stderr, "FAIL: %v\n", err)
			status = 1
			continue
		}
		args := []string{"test", "-json", "-count=" + count}
		if runSet {
			args = append(args, "-run="+runVal)
		}
		if benchSet {
			args = append(args, "-bench="+benchVal)
		}
		for _, name := range []string{"test.benchmem", "test.benchtime", "test.timeout", "test.v", "test.short"} {
			if v, ok := set[name]; ok {
				args = append(args, "-"+strings.TrimPrefix(name, "test.")+"="+v)
			}
		}
		ctx, cancel := context.WithTimeout(context.Background(), timeout+45*time.Second)
		cmd := exec.CommandContext(ctx, "go", args...)
		cmd.Dir = wd
		var outBuf, errBuf bytes.Buffer
		cmd.Stdout = &outBuf
		cmd.Stderr = &errBuf
		runErr := cmd.Run()
		timedOut := ctx.Err() == context.DeadlineExceeded
		cancel()

		passed := map[string]bool{}
		skipped := map[string]bool{}
		failed := map[string]bool{}
		var text strings.Builder
		sc := bufio.NewScanner(&outBuf)
		sc.Buffer(make([]byte, 64*1024), 4*1024*1024)
		jsonSeen := false
		for sc.Scan() {
			line := sc.Bytes()
			var ev testEvent
			if len(line) > 0 && line[0] == '{' && json.Unmarshal(line, &ev) == nil {
				jsonSeen = true
				if ev.Output != "" {
					text.WriteString(ev.Output)
				}
				if ev.Test != "" {
					switch ev.Action {
					case "pass":
						passed[ev.Test] = true
					case "skip":
						skipped[ev.Test] = true
					case "fail":
						failed[ev.Test] = true
					}
				}
				continue
			}
			text.Write(line)
			text.WriteByte('\n')
		}
		// Preserve actual child test output (including --- PASS and benchmark lines).
		fmt.Print(text.String())
		if errBuf.Len() > 0 {
			fmt.Fprint(os.Stderr, errBuf.String())
		}
		if !jsonSeen && outBuf.Len() > 0 {
			// Non-JSON fallback (e.g. an old toolchain); keep raw output visible.
			fmt.Print(outBuf.String())
		}
		if timedOut {
			fmt.Fprintf(os.Stderr, "FAIL: %s: go test timed out after %v\n", wd, timeout+45*time.Second)
			status = 1
			continue
		}
		if runErr != nil {
			fmt.Fprintf(os.Stderr, "FAIL: %s: go test failed: %v\n", wd, runErr)
			status = 1
			continue
		}
		if !jsonSeen {
			fmt.Fprintf(os.Stderr, "FAIL: %s: no go test -json events parsed\n", wd)
			status = 1
			continue
		}

		benchLines := strings.Split(text.String(), "\n")
		for _, it := range items {
			if it.test {
				if passed[it.t.Test] {
					fmt.Printf("TARGET OK test %s [%s %s]\n", it.t.Test, it.t.ID, it.t.Arch)
				} else if skipped[it.t.Test] {
					fmt.Fprintf(os.Stderr, "FAIL: target test %s was SKIPPED (not a pass) [%s %s]\n", it.t.Test, it.t.ID, it.t.Arch)
					status = 1
				} else if failed[it.t.Test] {
					fmt.Fprintf(os.Stderr, "FAIL: target test %s FAILED [%s %s]\n", it.t.Test, it.t.ID, it.t.Arch)
					status = 1
				} else {
					fmt.Fprintf(os.Stderr, "FAIL: target test %s did not run [%s %s]\n", it.t.Test, it.t.ID, it.t.Arch)
					status = 1
				}
			}
			if it.bench {
				ok, why := benchPassed(benchLines, it.t.Bench)
				if ok {
					fmt.Printf("TARGET OK bench %s [%s %s]\n", it.t.Bench, it.t.ID, it.t.Arch)
				} else {
					fmt.Fprintf(os.Stderr, "FAIL: target benchmark %s: %s [%s %s]\n", it.t.Bench, why, it.t.ID, it.t.Arch)
					status = 1
				}
			}
		}
	}
	if status == 0 {
		fmt.Printf("PASS: %d target(s) verified on %s/%s\n", totalSelected, goos, goarch)
	}
	return status
}

func mineInDir(mine []target, wd string) []target {
	var out []target
	for _, t := range mine {
		if t.WorkDir == wd {
			out = append(out, t)
		}
	}
	return out
}

func checkList(wd string, ts []target) error {
	cmd := exec.Command("go", "list", "-json", ".")
	cmd.Dir = wd
	var out, errb bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errb
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("%s: go list failed: %v: %s", wd, err, strings.TrimSpace(errb.String()))
	}
	var pkg listPkg
	if err := json.Unmarshal(out.Bytes(), &pkg); err != nil {
		return fmt.Errorf("%s: parse go list output: %v", wd, err)
	}
	sfile := map[string]bool{}
	for _, f := range pkg.SFiles {
		sfile[f] = true
	}
	gofile := map[string]bool{}
	for _, f := range pkg.GoFiles {
		gofile[f] = true
	}
	fmt.Printf("go list %s: ImportPath=%s SFiles=%v GoFiles=%v\n", wd, pkg.ImportPath, pkg.SFiles, pkg.GoFiles)
	for _, t := range ts {
		for _, f := range t.SFiles {
			if !sfile[f] {
				return fmt.Errorf("%s: expected assembly %s not in SFiles %v (target %s)", wd, f, pkg.SFiles, t.ID)
			}
		}
		for _, f := range t.AbsentSFiles {
			if sfile[f] {
				return fmt.Errorf("%s: file %s must not be compiled (target %s)", wd, f, t.ID)
			}
		}
		for _, f := range t.GoFiles {
			if !gofile[f] {
				return fmt.Errorf("%s: expected Go file %s not in GoFiles %v (target %s)", wd, f, pkg.GoFiles, t.ID)
			}
		}
	}
	return nil
}

func benchPassed(lines []string, bench string) (bool, string) {
	re := regexp.MustCompile("^\\s*" + regexp.QuoteMeta(bench) + "-\\d+\\s+\\d+\\s+[0-9.]+\\s+ns/op(?:\\s|$)")
	found := false
	for _, ln := range lines {
		if re.MatchString(ln) {
			found = true
			if !strings.Contains(ln, "B/op") || !strings.Contains(ln, "allocs/op") {
				return false, "benchmark line missing B/op or allocs/op (use -benchmem): " + strings.TrimSpace(ln)
			}
		}
	}
	if !found {
		return false, "no benchmark result line with ns/op"
	}
	return true, ""
}
