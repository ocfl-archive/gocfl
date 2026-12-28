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

// Package version defines the supported OCFL versions and provides utilities
// for version comparison and specification access.
package version

import (
	_ "embed"
	"regexp"
	"slices"
)

// OCFLVersion represents an OCFL specification version string.
type OCFLVersion string

// String returns the string representation of the OCFL version.
func (v OCFLVersion) String() string {
	return string(v)
}

const (
	// V11 represents OCFL version 1.1.
	V11 OCFLVersion = "1.1"
	// V10 represents OCFL version 1.0.
	V10 OCFLVersion = "1.0"
	// V20 represents OCFL version 2.0 (future version).
	V20 OCFLVersion = "2.0"
)

// ValidVersions contains all supported OCFL versions.
var ValidVersions = []OCFLVersion{
	V11,
	V10,
	V20,
}

// FloatVersions maps OCFL versions to their float64 representation for comparison.
var FloatVersions = map[OCFLVersion]float64{
	V11: 1.1,
	V10: 1.0,
	V20: 2.0,
}

// Default is the default OCFL version used when no version is specified.
const Default = V11

// OCFLSpec10 contains the full text of the OCFL 1.0 specification.
//
//go:embed ocfl_spec_1.0.md
var OCFLSpec10 string

// OCFLSpec11 contains the full text of the OCFL 1.1 specification.
//
//go:embed ocfl_spec_1.1.md
var OCFLSpec11 string

// Spec maps OCFL versions to their respective specification documents.
var Spec = map[OCFLVersion]string{
	V10: OCFLSpec10,
	V11: OCFLSpec11,
}

// OCFLStorageRootVersionNamasteRegexp is the regular expression for the Namaste file in the storage root.
var OCFLStorageRootVersionNamasteRegexp = regexp.MustCompile("^0=ocfl_([0-9]+\\.[0-9]+)$")

// ValidVersion checks if the given version is supported.
func ValidVersion(ver OCFLVersion) bool {
	return slices.Contains(ValidVersions, ver)
}

// Less compares two OCFL versions and returns true if ver is less than ver2.
func Less(ver OCFLVersion, ver2 OCFLVersion) bool {
	if !ValidVersion(ver) {
		return false
	}
	if !ValidVersion(ver2) {
		return false
	}
	return FloatVersions[ver] < FloatVersions[ver2]
}

// GetInventoryType returns the standard inventory specification URI for the OCFL version.
func (v OCFLVersion) GetInventoryType() string {
	switch v {
	case V10:
		return "https://ocfl.io/1.0/spec/#inventory"
	case V11:
		return "https://ocfl.io/1.1/spec/#inventory"
	case V20:
		return "https://ocfl.io/2.0/spec/#inventory"
	default:
		return "https://ocfl.io/1.1/spec/#inventory"
	}
}
