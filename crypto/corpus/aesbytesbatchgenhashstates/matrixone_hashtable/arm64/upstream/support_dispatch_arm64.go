// Copyright 2021 Matrix Origin
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package hashtable

// Same dispatch logic as upstream hash_amd64.go / hash_arm64.go init(): the AES
// kernel replaces the byte-batch hash when AVX/NEON and AES are available.
// Upstream imports golang.org/x/sys/cpu; this test support reads the same CPU
// feature flags from /proc/cpuinfo instead so the module stays offline and
// dependency-free.

import (
	"os"
	"strings"
)

// Same-version upstream declaration from string_hash_map.go (zero-initialized
// padding used for keys shorter than 16 bytes; see upstream hash_test.go).
var StrKeyPadding [16]byte

func cpuHasFlags(want ...string) bool {
	b, err := os.ReadFile("/proc/cpuinfo")
	if err != nil {
		return false
	}
	for _, line := range strings.Split(string(b), "\n") {
		if strings.HasPrefix(line, "flags") || strings.HasPrefix(line, "Features") {
			fields := string(line)
			for _, w := range want {
				if !strings.Contains(fields, w) {
					return false
				}
			}
			return true
		}
	}
	return false
}

func init() {
	if cpuHasFlags("avx", "aes") || cpuHasFlags("aes", "pmull") {
		BytesBatchGenHashStates = aesBytesBatchGenHashStates
	}
}
