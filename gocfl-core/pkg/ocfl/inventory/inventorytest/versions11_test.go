package inventorytest

import (
	"testing"

	"github.com/ocfl-archive/gocfl/gocfl-core/pkg/ocfl/version"
)

func Test_VersionsJSONMarshal11(t *testing.T) {
	genericVersionsJSONMarshal(version.V11, t)
}

func Test_VersionsJSONUnmarshal11(t *testing.T) {
	genericVersionsJSONUnmarshal(version.V11, t)
}

func Test_VersionsInvalidJSON11(t *testing.T) {
	genericVersionsInvalidJSON(version.V11, t)
}

func Test_VersionsCheck11(t *testing.T) {
	genericVersionsCheck(version.V11, t)
}
