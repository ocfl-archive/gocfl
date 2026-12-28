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

package display

import (
	"slices"
)

func InsertSortedUniqueFunc[S interface{ ~[]E }, E any](s S, e E, cmp func(E, E) int) S {
	i, found := slices.BinarySearchFunc(s, e, cmp)
	if found {
		return s
	}
	s = append(s, e)
	copy(s[i+1:], s[i:])
	s[i] = e
	return s
}
