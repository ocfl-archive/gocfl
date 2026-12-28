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

package extension

import (
	"slices"
	"strings"
)

// CommunityExtensionRegistryRevision identifies the OCFL/extensions index snapshot linked by https://ocfl.github.io/extensions/.
const CommunityExtensionRegistryRevision = "befc324d43196d4859aee86ca9caeb0444f452ce"

var communityRegisteredExtensions = []string{
	"initial",
	"0001-digest-algorithms",
	"0002-flat-direct-storage-layout",
	"0003-hash-and-id-n-tuple-storage-layout",
	"0004-hashed-n-tuple-storage-layout",
	"0005-mutable-head",
	"0006-flat-omit-prefix-storage-layout",
	"0007-n-tuple-omit-prefix-storage-layout",
	"0008-schema-registry",
	"0009-digest-algorithms",
	"0010-differential-n-tuple-omit-prefix-storage-layout",
	"0011-direct-clean-path-layout",
	"0012-hash-and-no-prefix-id-n-tuple-storage-layout",
}

// IsRegisteredExtensionName checks an extension name against the built-in community registry or its configured replacement.
func IsRegisteredExtensionName(name string, params map[string]string) bool {
	if configured, ok := params[ParamRegisteredExtensions]; ok {
		for _, registeredName := range strings.Split(configured, ",") {
			if strings.TrimSpace(registeredName) == name {
				return true
			}
		}
		return false
	}
	return slices.Contains(communityRegisteredExtensions, name)
}
