package variants

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

var versions = []string{"linux_clash_legacy", "linux_gvisor"}

func TestMain(m *testing.M) {
	flag.Parse()
	if runtime.GOARCH != "amd64" && runtime.GOARCH != "arm64" {
		fmt.Printf("SKIP: unsupported architecture %s\n", runtime.GOARCH)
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
		child.Dir = filepath.Join(version, "isolated")
		child.Stdout = os.Stdout
		child.Stderr = os.Stderr
		if err := child.Run(); err != nil {
			fmt.Fprintf(os.Stderr, "%s: %v\n", version, err)
			status = 1
		}
	}
	os.Exit(status)
}
