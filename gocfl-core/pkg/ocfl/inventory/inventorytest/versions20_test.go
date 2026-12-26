package inventorytest

import (
	"testing"

	"github.com/ocfl-archive/gocfl/gocfl-core/pkg/ocfl/version"
)

func Test_VersionsJSONMarshal20(t *testing.T) {
	genericVersionsJSONMarshal(version.V20, t)
}

func Test_VersionsJSONUnmarshal20(t *testing.T) {
	genericVersionsJSONUnmarshal(version.V20, t)
}

func Test_VersionsInvalidJSON20(t *testing.T) {
	genericVersionsInvalidJSON(version.V20, t)
}

func Test_VersionsCheck20(t *testing.T) {
	genericVersionsCheck(version.V20, t)
}
