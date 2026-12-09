package inventorytest

import (
	"testing"

	"github.com/ocfl-archive/gocfl/v3/pkg/ocfl/version"
)

func Test_UserJSONMarshal20(t *testing.T) {
	genericUserJSONMarshal(version.V20, t)
}

func Test_UserJSONUnmarshal20(t *testing.T) {
	genericUserJSONUnmarshal(version.V20, t)
}

func Test_UserInvalidJSON20(t *testing.T) {
	genericUserInvalidJSON(version.V20, t)
}

func Test_UserInvalidAddressCheck20(t *testing.T) {
	genericUserInvalidAddressCheck(version.V20, t)
}
