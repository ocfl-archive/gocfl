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
