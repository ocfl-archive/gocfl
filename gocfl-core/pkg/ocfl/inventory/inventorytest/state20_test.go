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
