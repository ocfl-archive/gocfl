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
	"testing"

	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/version"
	"github.com/stretchr/testify/require"
)

func TestObjectUpdate(t *testing.T) {
	testObjectUpdate(t, version.V11)
}

func TestObjectUpdate20(t *testing.T) {
	testObjectUpdate(t, version.V20)
}

func testObjectUpdate(t *testing.T, ocflVer version.OCFLVersion) {
	env := SetupTestEnv(t, ocflVer)
	objID := "test-object"
	obj, _ := CreateTestObject(t, env, objID, ocflVer)

	// 5. Erste Version hinzufügen (v1)
	vw1, err := obj.StartUpdate("initial version", "GOCFL", "mailto:ocfl@ocflarchive", false)
	require.NoError(t, err)

	testFileName1 := "test1.txt"
	testContent1 := []byte("Hello OCFL v1")
	err = vw1.AddData(testContent1, testFileName1, false, "", false, false)
	require.NoError(t, err)

	err = vw1.Close()
	require.NoError(t, err)

	// 6. Zweite Version hinzufügen (v2)
	vw2, err := obj.StartUpdate("second version", "GOCFL", "mailto:ocfl@ocflarchive", false)
	require.NoError(t, err)

	// Neue Datei hinzufügen
	testFileName2 := "test2.txt"
	testContent2 := []byte("Hello OCFL v2")
	err = vw2.AddData(testContent2, testFileName2, false, "", false, false)
	require.NoError(t, err)

	// Bestehende Datei ändern (OCFL erlaubt das Ersetzen durch einfaches AddData mit gleichem Pfad)
	testContent1Updated := []byte("Hello OCFL v1 (updated in v2)")
	err = vw2.AddData(testContent1Updated, testFileName1, false, "", false, false)
	require.NoError(t, err)

	err = vw2.Close()
	require.NoError(t, err)

	// 7. Dritte Version hinzufügen (v3): Rename, Delete, Update
	vw3, err := obj.StartUpdate("third version", "GOCFL", "mailto:ocfl@ocflarchive", false)
	require.NoError(t, err)

	// Rename: test2.txt -> test2_renamed.txt
	err = vw3.RenameFile(testFileName2, "test2_renamed.txt", "")
	require.NoError(t, err)

	// Delete: test1.txt
	err = vw3.DeleteFile(testFileName1, "")
	require.NoError(t, err)

	// Update (AddData): test3.txt hinzufügen
	testFileName3 := "test3.txt"
	testContent3 := []byte("Hello OCFL v3")
	err = vw3.AddData(testContent3, testFileName3, false, "", false, false)
	require.NoError(t, err)

	err = vw3.Close()
	require.NoError(t, err)

	// 8. Verifizierung
	// Wir laden das Objekt neu über ein Lese-Dateisystem
	loadedObj, _, loadedObjCloser := ReloadObject(t, env, objID)
	defer func() { _ = loadedObjCloser.Close() }()

	// Validierung des Objekts
	validator := loadedObj.GetValidator()
	defer func() { _ = validator.Close() }()
	validationErr := validator.Validate()
	if ocflVer != version.V20 {
		require.NoError(t, validationErr, "Object validation should pass")
	}

	validationErrors := env.OCFLLogger.ValidationErrors()
	var errCount, warnCount int
	for _, vErr := range validationErrors {
		if vErr.Code[0] == 'W' {
			t.Logf("Warning: %s", vErr.Error())
			warnCount++
		} else {
			t.Errorf("Error: %s", vErr.Error())
			errCount++
		}
	}
	t.Logf("Validation Summary: %d errors, %d warnings", errCount, warnCount)
	if errCount > 0 {
		t.Errorf("Validation failed with %d errors", errCount)
	}

	// Inventory abrufen
	inv := loadedObj.GetInventory()
	require.NotNil(t, inv)

	// Prüfe ID
	require.Equal(t, objID, inv.GetID())

	// Prüfe Head (sollte v3 sein)
	require.Equal(t, "v3", inv.GetHead().String())

	// Prüfe Dateien im State von v3
	foundTest1 := false
	foundTest2Original := false
	foundTest2Renamed := false
	foundTest3 := false
	err = inv.IterateFiles(inv.GetHead(), func(internal []string, external []string, digest string) error {
		for _, ext := range external {
			if ext == testFileName1 {
				foundTest1 = true
			}
			if ext == testFileName2 {
				foundTest2Original = true
			}
			if ext == "test2_renamed.txt" {
				foundTest2Renamed = true
			}
			if ext == testFileName3 {
				foundTest3 = true
			}
		}
		return nil
	})
	require.NoError(t, err)
	require.False(t, foundTest1, "test1.txt should NOT be in v3 state (deleted)")
	require.False(t, foundTest2Original, "test2.txt should NOT be in v3 state under original name (renamed)")
	require.True(t, foundTest2Renamed, "test2_renamed.txt should be in v3 state")
	require.True(t, foundTest3, "test3.txt should be in v3 state")
}
