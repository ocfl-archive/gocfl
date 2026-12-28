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

package inventorytest

import (
	"testing"

	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/version"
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
