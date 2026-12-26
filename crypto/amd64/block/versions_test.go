package variants

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"testing"
)

// Independent packages retain their original symbols. Report failures from
// every version and use the subpackage benchmark timers, never process time.
func TestMain(m *testing.M) {
	flag.Parse()
	if runtime.GOARCH != "amd64" {
		fmt.Printf("SKIP: unsupported architecture %s\n", runtime.GOARCH)
		return
	}
	var versions []string
	switch runtime.GOOS {
	case "linux":
		versions = []string{"linux_biscuit_and_2_more_sha256", "linux_biscuit_and_2_more_sha512", "linux_biscuit_and_golang_runtime_reading_md5", "linux_cfssl_sha1", "linux_cfssl_sha256", "linux_cfssl_sha512", "linux_cloudflare_go_notsha256", "linux_cloudflare_go_sha256", "linux_golang_go_and_2_more_sha256", "linux_golang_go_and_tango_sha1"}
	default:
		fmt.Printf("SKIP: no implementation for %s\n", runtime.GOOS)
		return
	}
	args := []string{"test", "-count=1"}
	flag.Visit(func(f *flag.Flag) {
		switch f.Name {
		case "test.run", "test.skip", "test.bench", "test.benchtime", "test.benchmem", "test.count", "test.cpu", "test.short", "test.timeout", "test.v", "test.failfast", "test.parallel":
			args = append(args, "-"+strings.TrimPrefix(f.Name, "test.")+"="+f.Value.String())
		}
	})
	status := 0
	for _, version := range versions {
		fmt.Println("==", version, "==")
		child := exec.Command("go", args...)
		child.Dir = version
		child.Stdout = os.Stdout
		child.Stderr = os.Stderr
		if err := child.Run(); err != nil {
			fmt.Fprintf(os.Stderr, "%s: %v\n", version, err)
			status = 1
		}
	}
	os.Exit(status)
}
