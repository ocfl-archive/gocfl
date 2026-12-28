// Copyright 2022-2026 University Library Basel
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

package inventoryimpl

import (
	"github.com/je4/utils/v2/pkg/checksum"
)

type FixityT map[checksum.DigestAlgorithm]map[string][]string

func (f FixityT) Checksums(filename string) map[checksum.DigestAlgorithm]string {
	result := map[checksum.DigestAlgorithm]string{}
	for da, dfs := range f {
		for d, fs := range dfs {
			found := false
			for _, fname := range fs {
				if fname == filename {
					result[da] = d
					found = true
					break
				}
			}
			if found {
				break
			}
		}
	}
	return result
}
