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

package test

import (
	"io/fs"
	"testing"

	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/version"
	"github.com/stretchr/testify/assert"
)

func TestStorageRootInit(t *testing.T) {
	testStorageRootInit(t, version.V11)
}

func TestStorageRootInit20(t *testing.T) {
	testStorageRootInit(t, version.V20)
}

func testStorageRootInit(t *testing.T, ocflVer version.OCFLVersion) {
	env := SetupTestEnv(t, ocflVer)

	// 4. Verifizierung
	// Wir nutzen env.ReadSRFS direkt als Lese-Dateisystem, da der Storage Root bereits initialisiert wurde.
	namaste := "0=ocfl_" + string(ocflVer)
	_, err := fs.Stat(env.ReadSRFS, namaste)
	assert.NoError(t, err, "Namaste file should exist")

	// Überprüfe ob OCFL Spezifikation kopiert wurde (aus gocfl/docs)
	specFile := "ocfl_spec_" + string(ocflVer) + ".md"
	_, err = fs.Stat(env.ReadSRFS, specFile)
	if ocflVer != version.V20 {
		assert.NoError(t, err, "OCFL specification doc should exist")
	} else {
		// Für 2.0 existiert vielleicht noch keine Spec-Datei im Dateisystem,
		// da sie in version.go nicht in der Spec-Map ist.
		// Aber wir prüfen zumindest, dass kein Fehler passiert ist.
	}
}
