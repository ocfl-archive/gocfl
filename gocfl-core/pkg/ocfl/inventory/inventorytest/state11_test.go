package inventorytest

import (
	"testing"

	"github.com/ocfl-archive/gocfl/gocfl-core/pkg/ocfl/version"
)

func Test_StateJSONMarshal11(t *testing.T) {
	genericStateJSONMarshal(version.V11, t)
}

func Test_StateJSONUnmarshal11(t *testing.T) {
	genericStateJSONUnmarshal(version.V11, t)
}

func Test_StateJSONUnmarshalError11(t *testing.T) {
	genericStateJSONUnmarshalError(version.V11, t)
}

func Test_StateDelete11(t *testing.T) {
	genericStateDelete(version.V11, t)
}

func Test_StateRename11(t *testing.T) {
	genericStateRename(version.V11, t)
}

func Test_StateUniqueness11(t *testing.T) {
	genericStateUniqueness(version.V11, t)
}
