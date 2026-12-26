package inventorytest

import (
	"testing"

	"github.com/ocfl-archive/gocfl/gocfl-core/pkg/ocfl/version"
)

func Test_VersionJSONMarshal11(t *testing.T) {
	genericVersionJSONMarshal(version.V11, t)
}

func Test_VersionJSONUnmarshal11(t *testing.T) {
	genericVersionJSONUnmarshal(version.V11, t)
}

func Test_VersionJSONUnmarshalError11(t *testing.T) {
	genericVersionJSONUnmarshalError(version.V11, t)
}

func Test_VersionState11(t *testing.T) {
	genericVersionState(version.V11, t)
}

func Test_VersionMessage11(t *testing.T) {
	genericVersionMessage(version.V11, t)
}

func Test_VersionCreated11(t *testing.T) {
	genericVersionCreated(version.V11, t)
}
