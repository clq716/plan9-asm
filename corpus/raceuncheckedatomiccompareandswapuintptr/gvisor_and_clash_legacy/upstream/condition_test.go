//go:build !race

package variants

import "testing"

func TestBuildCondition(t *testing.T) { t.Skip("requires go test -race") }
