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

package object

// StatInfo is a type for statistical information about an OCFL object.
type StatInfo int64

//goland:noinspection GoUnusedConst
const (
	StatObjectFolders          StatInfo = iota // Count of folders in the object.
	StatExtension                              // Extension information.
	StatExtensionConfigs                       // Extension configuration information.
	StatObjects                                // Count of objects.
	StatObjectVersions                         // Count of object versions.
	StatObjectVersionState                     // State of object versions.
	StatObjectManifest                         // Object manifest information.
	StatObjectExtension                        // Object extension information.
	StatObjectExtensionConfigs                 // Object extension configuration information.
)

// StatInfoString maps string representations to StatInfo values.
var StatInfoString = map[string]StatInfo{
	"ObjectFolders":          StatObjectFolders,
	"Extension":              StatExtension,
	"ExtensionConfigs":       StatExtensionConfigs,
	"Objects":                StatObjects,
	"ObjectVersions":         StatObjectVersions,
	"ObjectVersionState":     StatObjectVersionState,
	"ObjectManifest":         StatObjectManifest,
	"ObjectExtension":        StatObjectExtension,
	"ObjectExtensionConfigs": StatObjectExtensionConfigs,
}
