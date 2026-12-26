//go:build linux && arm64

package variants

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"testing"
)

// These upstream versions use identical external symbol names. Use separate
// test binaries and return their own benchmark data without wrapper timings.
func TestMain(m *testing.M) {
	flag.Parse()
	opts := []string{"test", "-count=1"}
	flag.Visit(func(f *flag.Flag) {
		switch f.Name {
		case "test.run", "test.bench", "test.benchtime", "test.benchmem", "test.count", "test.short", "test.cpu", "test.v":
			opts = append(opts, "-"+f.Name[5:]+"="+f.Value.String())
		}
	})
	status := 0
	for _, version := range []string{"linux_ehoney", "linux_biscuit_and_golang_runtime_reading"} {
		fmt.Println(version)
		c := exec.Command("go", opts...)
		c.Dir = version
		c.Stdout = os.Stdout
		c.Stderr = os.Stderr
		if err := c.Run(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			status = 1
		}
	}
	os.Exit(status)
}
