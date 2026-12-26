package inventorytest

import (
	"testing"

	"github.com/ocfl-archive/gocfl/gocfl-core/pkg/ocfl/version"
)

func Test_StateJSONMarshal20(t *testing.T) {
	genericStateJSONMarshal(version.V20, t)
}

func Test_StateJSONUnmarshal20(t *testing.T) {
	genericStateJSONUnmarshal(version.V20, t)
}

func Test_StateJSONUnmarshalError20(t *testing.T) {
	genericStateJSONUnmarshalError(version.V20, t)
}

func Test_StateDelete20(t *testing.T) {
	genericStateDelete(version.V20, t)
}

func Test_StateRename20(t *testing.T) {
	genericStateRename(version.V20, t)
}

func Test_StateUniqueness20(t *testing.T) {
	genericStateUniqueness(version.V20, t)
}
