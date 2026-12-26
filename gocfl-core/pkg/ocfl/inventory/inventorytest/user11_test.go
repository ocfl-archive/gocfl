package inventorytest

import (
	"testing"

	"github.com/ocfl-archive/gocfl/gocfl-core/pkg/ocfl/version"
)

func Test_UserJSONMarshal11(t *testing.T) {
	genericUserJSONMarshal(version.V11, t)
}

func Test_UserJSONUnmarshal11(t *testing.T) {
	genericUserJSONUnmarshal(version.V11, t)
}

func Test_UserInvalidJSON11(t *testing.T) {
	genericUserInvalidJSON(version.V11, t)
}

func Test_UserInvalidAddressCheck11(t *testing.T) {
	genericUserInvalidAddressCheck(version.V11, t)
}
