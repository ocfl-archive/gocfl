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
