package delta
import (
 "testing"
 "runtime"
 "os"
 "strings"
)
// Require advertised CPU capabilities before entering an ISA-specific implementation.
func Require(tb testing.TB) {
 tb.Helper()
 if runtime.GOARCH!="amd64" || "abm avx avx2"=="" {return}
 data,err:=os.ReadFile("/proc/cpuinfo")
 if err!=nil{tb.Skip("cannot determine CPU capabilities")}
 line,_,_:=strings.Cut(string(data),"\n\n")
 available:=map[string]bool{}
 for _,f:=range strings.Fields(line){available[f]=true}
 for _,f:=range strings.Fields("abm avx avx2"){
   if !available[f]{tb.Skipf("missing CPU feature %s",f)}
 }
}
