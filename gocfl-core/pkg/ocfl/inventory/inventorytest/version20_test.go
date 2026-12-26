package inventorytest

import (
	"testing"

	"github.com/ocfl-archive/gocfl/gocfl-core/pkg/ocfl/version"
)

func Test_VersionJSONMarshal20(t *testing.T) {
	genericVersionJSONMarshal(version.V20, t)
}

func Test_VersionJSONUnmarshal20(t *testing.T) {
	genericVersionJSONUnmarshal(version.V20, t)
}

func Test_VersionJSONUnmarshalError20(t *testing.T) {
	genericVersionJSONUnmarshalError(version.V20, t)
}

func Test_VersionState20(t *testing.T) {
	genericVersionState(version.V20, t)
}

func Test_VersionMessage20(t *testing.T) {
	genericVersionMessage(version.V20, t)
}

func Test_VersionCreated20(t *testing.T) {
	genericVersionCreated(version.V20, t)
}
