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

//nolint:all
package inventoryimpl

import (
	"context"
	"encoding/json/v2"
	"fmt"
	"io"
	"log"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"emperror.dev/errors"
	"github.com/je4/utils/v2/pkg/checksum"
	"github.com/je4/utils/v2/pkg/zLogger"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/inventory"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/validation"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/version"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfllogger"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfllogger/ocflloggerimpl"
	"github.com/rs/zerolog"
)

type fileData struct {
	stateFilename    []string
	manifestFilename string
	checksumData     map[checksum.DigestAlgorithm]string
}

type inventoryTest struct {
	testData          string
	fileData          fileData
	modified          bool
	getChecksum       string
	expectedFiles     []string
	expectedFilesFlat []string
	// Brittle and prone to break with i18n but might be useful in
	// these early tests to discuss.
	manifestText  string
	expectedError error
}

// Basic inventory that can be partially loaded into memory. Ideally
// we would do more with the version and fixity field but they're not
// used that this point in the code.
//
// The field : "versions": {"v1": {
// cannot be loaded into memory at this point but I could be
// initializing a portion of the code incorrectly.
//
// Only Manifest is updated in this test.
var inventoryEx1 = `
{
   "id": "ex:1",
   "type": "https://ocfl.io/1.1/spec/#inventory",
   "digestAlgorithm": "sha512",
   "head": "v1",
   "manifest": {
      "1a873f7ee602d253faa48a3fb64dde4202194611264f5f33541daaec4400a808c2100b90cda575c1f1a8b0465fa1f8d8c8c4336decd6845d26fbb904060937ea": [
         "v1/content/test.file1"
      ],
      "2a873f7ee602d253faa48a3fb64dde4202194611264f5f33541daaec4400a808c2100b90cda575c1f1a8b0465fa1f8d8c8c4336decd6845d26fbb904060937ea": [
         "v1/content/test.file2"
      ]
   },
   "fixity": {}
}
`

var inventoryTests = []inventoryTest{
	// Adds duplicate with different filename. 3 files, 2 unique.
	{
		testData: inventoryEx1,
		fileData: fileData{
			stateFilename:    []string{"add.file1"},
			manifestFilename: "v1/content/add.file1",
			checksumData: map[checksum.DigestAlgorithm]string{
				checksum.DigestSHA512: "1a873f7ee602d253faa48a3fb64dde4202194611264f5f33541daaec4400a808c2100b90cda575c1f1a8b0465fa1f8d8c8c4336decd6845d26fbb904060937ea",
			},
		},
		modified:          true,
		getChecksum:       "1a873f7ee602d253faa48a3fb64dde4202194611264f5f33541daaec4400a808c2100b90cda575c1f1a8b0465fa1f8d8c8c4336decd6845d26fbb904060937ea",
		expectedFiles:     []string{"v1/content/test.file1", "v1/content/add.file1"},
		expectedFilesFlat: []string{"v1/content/test.file2", "v1/content/test.file1", "v1/content/add.file1"},
		manifestText:      "3 files (2 unique)",
	},
	// Adds new filename filename. 3 files, 3 unique.
	{
		testData: inventoryEx1,
		fileData: fileData{
			stateFilename:    []string{"add.file1"},
			manifestFilename: "v1/content/add.file1",
			checksumData: map[checksum.DigestAlgorithm]string{
				checksum.DigestSHA512: "3a873f7ee602d253faa48a3fb64dde4202194611264f5f33541daaec4400a808c2100b90cda575c1f1a8b0465fa1f8d8c8c4336decd6845d26fbb904060937ea",
			},
		},
		modified:          true,
		getChecksum:       "3a873f7ee602d253faa48a3fb64dde4202194611264f5f33541daaec4400a808c2100b90cda575c1f1a8b0465fa1f8d8c8c4336decd6845d26fbb904060937ea",
		expectedFiles:     []string{"v1/content/add.file1"},
		expectedFilesFlat: []string{"v1/content/test.file2", "v1/content/test.file1", "v1/content/add.file1"},
		manifestText:      "3 files (3 unique)",
	},
	// Tries to add an identical file with same checksum and name.
	// 2 files 2 unique.
	{
		testData: inventoryEx1,
		fileData: fileData{
			stateFilename:    []string{"test.file1"},
			manifestFilename: "v1/content/test.file1",
			checksumData: map[checksum.DigestAlgorithm]string{
				checksum.DigestSHA512: "1a873f7ee602d253faa48a3fb64dde4202194611264f5f33541daaec4400a808c2100b90cda575c1f1a8b0465fa1f8d8c8c4336decd6845d26fbb904060937ea",
			},
		},
		modified:          false,
		getChecksum:       "1a873f7ee602d253faa48a3fb64dde4202194611264f5f33541daaec4400a808c2100b90cda575c1f1a8b0465fa1f8d8c8c4336decd6845d26fbb904060937ea",
		expectedFiles:     []string{"v1/content/test.file1"},
		expectedFilesFlat: []string{"v1/content/test.file2", "v1/content/test.file1"},
		manifestText:      "2 files (2 unique)",
	},
}

func addFileTest(t *testing.T, test inventoryTest) {
	ctx := context.TODO()
	var zlogger zLogger.ZLogger = new(zerolog.New(os.Stderr).With().Str("timestamp", time.Now().String()).Logger())
	var logger = ocflloggerimpl.NewOCFLLogger(ctx, zlogger, nil, version.Default, nil)

	// Initial state.
	testState := &stateBase{
		State: map[string][]string{
			"1a873f7ee602d253faa48a3fb64dde4202194611264f5f33541daaec4400a808c2100b90cda575c1f1a8b0465fa1f8d8c8c4336decd6845d26fbb904060937ea": {"test.file1"},
			"2a873f7ee602d253faa48a3fb64dde4202194611264f5f33541daaec4400a808c2100b90cda575c1f1a8b0465fa1f8d8c8c4336decd6845d26fbb904060937ea": {"test.file2"},
		},
	}

	testVersion := &versionBase{
		Created: inventory.NewOCFLTime(time.Now()),
		Message: inventory.NewOCFLString(""),
		State:   testState,
	}

	testVersions := &versionsBase{
		// It is unclear why it isn't possible to load the JSON version
		// into memory so we do it manually.
		versions:    map[int]inventory.Version{0: testVersion},
		versionInts: map[string]int{"v1": 0},
	}

	testInventory := InventoryBase{
		Manifest: &ManifestBase{
			manifest: map[string][]string{},
		},
		Versions: testVersions,
		Fixity: &FixityBase{
			fixity: map[checksum.DigestAlgorithm]map[string][]string{},
		},
	}

	err := json.Unmarshal([]byte(test.testData), &testInventory)
	if err != nil {
		t.Fatal("error unmarshalling JSON from test:", err)
	}

	testInventory.logger = logger
	err = testInventory.AddFile(
		test.fileData.stateFilename,
		test.fileData.manifestFilename,
		test.fileData.checksumData,
	)
	if err != nil {
		t.Errorf("error is not nil: %s", err)
	}

	if testInventory.modified != test.modified {
		t.Errorf(
			"modified state incorrectly updated as '%t', expected: '%t'",
			testInventory.modified,
			test.modified,
		)
	}

	resManifest := testInventory.Manifest
	if fmt.Sprintf("%s", resManifest) != test.manifestText {
		t.Errorf(
			"didn't receive the correct manifest text: '%s' expectedd '%s'",
			resManifest,
			test.manifestText,
		)
	}

	files, err := resManifest.GetFiles(test.getChecksum)
	if err != nil {
		t.Errorf("retrieving from manifest should be nil: %s", err)
	}

	if !reflect.DeepEqual(files, test.expectedFiles) {
		t.Errorf(
			"manifest is incorrect for checksum, retrieved '%s', expected '%s'",
			files,
			test.expectedFiles,
		)
	}

	fileList := resManifest.GetFilesFlat()
	for file := range fileList {
		if !slices.Contains(test.expectedFilesFlat, strings.TrimSpace(file)) {
			log.Println(file)
			t.Errorf(
				"file '%s' not in expected file list, expected '%s'",
				file,
				test.expectedFilesFlat,
			)
		}
	}
}

func TestAddFile(t *testing.T) {
	for _, test := range inventoryTests {
		addFileTest(t, test)
	}
}

var inventoryEx2 = `
{
   "id": "ex:1",
   "type": "https://ocfl.io/1.1/spec/#inventory",
   "digestAlgorithm": "sha512",
   "head": "v1",
   "manifest": {
      "1a873f7ee602d253faa48a3fb64dde4202194611264f5f33541daaec4400a808c2100b90cda575c1f1a8b0465fa1f8d8c8c4336decd6845d26fbb904060937ea": [
         "v1/content/test.file1"
      ],
      "2a873f7ee602d253faa48a3fb64dde4202194611264f5f33541daaec4400a808c2100b90cda575c1f1a8b0465fa1f8d8c8c4336decd6845d26fbb904060937ea": [
         "v1/content/test.file2"
      ]
   },
   "fixity": {}
}
`

var inventoryEx3 = `
{
   "id": "ex:1",
   "type": "https://ocfl.io/1.1/spec/#inventory",
   "digestAlgorithm": "md5",
   "head": "v1",
   "manifest": {
      "1a873f7ee602d253faa48a3fb64dde4202194611264f5f33541daaec4400a808c2100b90cda575c1f1a8b0465fa1f8d8c8c4336decd6845d26fbb904060937ea": [
         "v1/content/test.file1"
      ],
      "2a873f7ee602d253faa48a3fb64dde4202194611264f5f33541daaec4400a808c2100b90cda575c1f1a8b0465fa1f8d8c8c4336decd6845d26fbb904060937ea": [
         "v1/content/test.file2"
      ]
   },
   "fixity": {}
}
`

const DigestFake checksum.DigestAlgorithm = "UnknownDigest"

var inventoryTestsChecksumError = []inventoryTest{
	// Uses an unknown checksum type. NB. also an invalid checkum string.
	{
		testData: inventoryEx2,
		fileData: fileData{
			stateFilename:    []string{""},
			manifestFilename: "",
			checksumData: map[checksum.DigestAlgorithm]string{
				DigestFake: "checksum123",
			},
		},
		modified:      false,
		expectedError: errors.New("no digest for 'sha512' in checksums"),
	},
	// Tries to add SHA512 checksum to MD5 manifest. NB. also an
	// invalid checkum string.
	{
		testData: inventoryEx3,
		fileData: fileData{
			stateFilename:    []string{""},
			manifestFilename: "",
			checksumData: map[checksum.DigestAlgorithm]string{
				checksum.DigestSHA512: "checksumSHA512",
			},
		},
		modified:      false,
		expectedError: errors.New("no digest for 'md5' in checksums"),
	},
}

func addFileTestChecksumError(t *testing.T, test inventoryTest) {
	ctx := context.TODO()
	var zlogger zLogger.ZLogger = new(zerolog.New(os.Stderr).With().Str("timestamp", time.Now().String()).Logger())
	var logger = ocflloggerimpl.NewOCFLLogger(ctx, zlogger, nil, version.Default, nil)

	// Initial state.
	testState := &stateBase{
		State: map[string][]string{
			"1a873f7ee602d253faa48a3fb64dde4202194611264f5f33541daaec4400a808c2100b90cda575c1f1a8b0465fa1f8d8c8c4336decd6845d26fbb904060937ea": {"test.file1"},
			"2a873f7ee602d253faa48a3fb64dde4202194611264f5f33541daaec4400a808c2100b90cda575c1f1a8b0465fa1f8d8c8c4336decd6845d26fbb904060937ea": {"test.file2"},
		},
	}

	testVersion := &versionBase{
		Created: inventory.NewOCFLTime(time.Now()),
		Message: inventory.NewOCFLString(""),
		State:   testState,
	}

	testVersions := &versionsBase{
		// It is unclear why it isn't possible to load the JSON version
		// into memory so we do it manually.
		versions:    map[int]inventory.Version{0: testVersion},
		versionInts: map[string]int{"v1": 0},
	}

	testInventory := InventoryBase{
		Manifest: &ManifestBase{
			manifest: map[string][]string{},
		},
		Versions: testVersions,
		Fixity: &FixityBase{
			fixity: map[checksum.DigestAlgorithm]map[string][]string{},
		},
	}

	err := json.Unmarshal([]byte(test.testData), &testInventory)
	if err != nil {
		t.Fatal("error unmarshalling JSON from test:", err)
	}

	testInventory.logger = logger
	err = testInventory.AddFile(
		test.fileData.stateFilename,
		test.fileData.manifestFilename,
		test.fileData.checksumData,
	)
	if err == nil {
		t.Fatal("error is nil, expected a checksum validation error")
	}

	if testInventory.modified != test.modified {
		t.Fatalf(
			"inventory modified incorrectly: '%t', expected: '%t'",
			testInventory.modified,
			test.modified,
		)
	}

	if err.Error() != test.expectedError.Error() {
		t.Fatalf("expectedd error '%s', got '%s'", err, test.expectedError)
	}
}

func TestAddFileChecksumErrors(t *testing.T) {
	for _, test := range inventoryTestsChecksumError {
		addFileTestChecksumError(t, test)
	}
}

func TestFileExistsWhenPathWasRemovedInLatestVersion(t *testing.T) {
	v1Number := inventory.NewVersionNumber().WithString("v1")
	v2Number := inventory.NewVersionNumber().WithString("v2")
	versions := &versionsBase{
		versions: map[int]inventory.Version{
			1: &versionBase{
				version: v1Number,
				State:   &stateBase{State: map[string][]string{"digest": {"image.tiff"}}},
			},
			2: &versionBase{
				version: v2Number,
				State:   &stateBase{State: map[string][]string{}},
			},
		},
		versionInts: map[string]int{"v1": 1, "v2": 2},
	}

	exists, err := versions.FileExists("image.tiff", "digest")
	if err != nil {
		t.Fatalf("checking a path removed in the latest version failed: %v", err)
	}
	if exists {
		t.Fatal("a path removed from the latest version was reported as existing")
	}
}

func TestInventoryCheckFilesUsesManifestDigests(t *testing.T) {
	const lowerDigest = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	upperDigest := strings.ToUpper(lowerDigest)

	tests := []struct {
		name            string
		manifestDigests []string
		stateDigest     string
		wantE050        bool
		wantE096        bool
	}{
		{name: "uppercase manifest and state", manifestDigests: []string{upperDigest}, stateDigest: upperDigest},
		{name: "case-exact state reference mismatch", manifestDigests: []string{upperDigest}, stateDigest: lowerDigest, wantE050: true},
		{name: "state digest absent from manifest", manifestDigests: []string{upperDigest}, stateDigest: strings.Repeat("b", 64), wantE050: true},
		{name: "duplicate digests differing by case", manifestDigests: []string{upperDigest, lowerDigest}, stateDigest: upperDigest, wantE096: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			ctx := context.Background()
			zlogger := new(zerolog.New(io.Discard))
			logger := ocflloggerimpl.NewOCFLLogger(ctx, zlogger, nil, version.V11, nil)
			inv, contentManifest := inventoryForDigestCheck(logger, test.manifestDigests, test.stateDigest)

			if err := inv.CheckFiles(contentManifest); err != nil {
				t.Fatalf("checking inventory files failed: %v", err)
			}

			var e050, e096 bool
			for _, diagnostic := range logger.ValidationErrors() {
				if diagnostic == nil {
					continue
				}
				switch diagnostic.Code {
				case validation.E050:
					e050 = true
				case validation.E096:
					e096 = true
				}
			}
			if e050 != test.wantE050 {
				t.Errorf("E050 present = %t, want %t", e050, test.wantE050)
			}
			if e096 != test.wantE096 {
				t.Errorf("E096 present = %t, want %t", e096, test.wantE096)
			}
		})
	}
}

func inventoryForDigestCheck(logger ocfllogger.OCFLLogger, manifestDigests []string, stateDigest string) (*InventoryBase, map[checksum.DigestAlgorithm]map[string][]string) {
	versionNumber := inventory.NewVersionNumber().WithString("v1")
	manifestFiles := make(map[string][]string, len(manifestDigests))
	var contentFiles []string
	for i, digest := range manifestDigests {
		file := fmt.Sprintf("v1/content/file%d.txt", i)
		manifestFiles[digest] = []string{file}
		contentFiles = append(contentFiles, file)
	}

	state := &stateBase{
		State:  map[string][]string{stateDigest: {"file.txt"}},
		logger: logger,
	}
	user := &userBase{
		Address: inventory.NewOCFLString("mailto:test@example.org"),
		Name:    inventory.NewOCFLString("Test"),
		logger:  logger,
	}
	versionEntry := &versionBase{
		version: versionNumber,
		Created: inventory.NewOCFLTime(time.Unix(1, 0)),
		Message: inventory.NewOCFLString("test"),
		State:   state,
		User:    user,
		logger:  logger,
	}
	versions := &versionsBase{
		versions:    map[int]inventory.Version{1: versionEntry},
		versionInts: map[string]int{"v1": 1},
		logger:      logger,
	}
	manifest := &ManifestBase{manifest: manifestFiles, logger: logger}
	fixity := &FixityBase{fixity: map[checksum.DigestAlgorithm]map[string][]string{}, logger: logger}
	inv := &InventoryBase{
		Id:               "https://example.org/object",
		Type:             inventory.Spec11,
		DigestAlgorithm:  checksum.DigestSHA512,
		Head:             versionNumber,
		ContentDirectory: "content",
		Manifest:         manifest,
		Versions:         versions,
		Fixity:           fixity,
		logger:           logger,
	}
	return inv, map[checksum.DigestAlgorithm]map[string][]string{
		checksum.DigestSHA512: {strings.ToLower(manifestDigests[0]): contentFiles},
	}
}

var inventoryTestVersionErrors = []inventoryTest{
	// Try adding a duplicate file but the version doesn't exist in
	// the base inventory.
	{
		testData: inventoryEx1,
		fileData: fileData{
			stateFilename:    []string{"test.file2"},
			manifestFilename: "v1/content/test.file2",
			checksumData: map[checksum.DigestAlgorithm]string{
				checksum.DigestSHA512: "2a873f7ee602d253faa48a3fb64dde4202194611264f5f33541daaec4400a808c2100b90cda575c1f1a8b0465fa1f8d8c8c4336decd6845d26fbb904060937ea",
			},
		},
		modified: false,
		expectedError: errors.New(
			"cannot add for duplicate of '[test.file2]' [2a873f7ee602d253faa48a3fb64dde4202194611264f5f33541daaec4400a808c2100b90cda575c1f1a8b0465fa1f8d8c8c4336decd6845d26fbb904060937ea]: version v1 not found",
		),
	},
	// The version entry cannot be resolved while checking for a duplicate.
	{
		testData: inventoryEx1,
		fileData: fileData{
			stateFilename:    []string{"test.file2"},
			manifestFilename: "v1/content/test.file2",
			checksumData: map[checksum.DigestAlgorithm]string{
				checksum.DigestSHA512: "9a873f7ee602d253faa48a3fb64dde4202194611264f5f33541daaec4400a808c2100b90cda575c1f1a8b0465fa1f8d8c8c4336decd6845d26fbb904060937ea",
			},
		},
		// TODO: This looks like an invalid condition as we get an error
		// and it is marked as modified which it is.
		modified: true,
		expectedError: errors.New(
			"cannot add for duplicate of '[test.file2]' [9a873f7ee602d253faa48a3fb64dde4202194611264f5f33541daaec4400a808c2100b90cda575c1f1a8b0465fa1f8d8c8c4336decd6845d26fbb904060937ea]: version v1 not found",
		),
	},
}

func addFileTestVersionErrors(t *testing.T, test inventoryTest) {
	ctx := context.TODO()
	var zlogger zLogger.ZLogger = new(zerolog.New(os.Stderr).With().Str("timestamp", time.Now().String()).Logger())
	var logger = ocflloggerimpl.NewOCFLLogger(ctx, zlogger, nil, version.Default, nil)

	// Initial state.
	testState := &stateBase{
		State: map[string][]string{
			"1a873f7ee602d253faa48a3fb64dde4202194611264f5f33541daaec4400a808c2100b90cda575c1f1a8b0465fa1f8d8c8c4336decd6845d26fbb904060937ea": {"test.file1"},
			"2a873f7ee602d253faa48a3fb64dde4202194611264f5f33541daaec4400a808c2100b90cda575c1f1a8b0465fa1f8d8c8c4336decd6845d26fbb904060937ea": {"test.file2"},
		},
	}

	vers := &inventory.VersionNumber{}
	vers.Init(99, "v1")

	testVersion := &versionBase{
		version: vers,
		Created: inventory.NewOCFLTime(time.Now()),
		Message: inventory.NewOCFLString(""),
		State:   testState,
	}

	testVersions := &versionsBase{
		// It is unclear why it isn't possible to load the JSON version
		// into memory so we do it manually.
		versions:    map[int]inventory.Version{0: testVersion},
		versionInts: map[string]int{"v1": 0},
	}

	testInventory := InventoryBase{
		Manifest: &ManifestBase{
			manifest: map[string][]string{},
		},
		Versions: testVersions,
		Fixity: &FixityBase{
			fixity: map[checksum.DigestAlgorithm]map[string][]string{},
		},
	}

	err := json.Unmarshal([]byte(test.testData), &testInventory)
	if err != nil {
		t.Fatal("error unmarshalling JSON from test:", err)
	}

	testInventory.logger = logger
	err = testInventory.AddFile(
		test.fileData.stateFilename,
		test.fileData.manifestFilename,
		test.fileData.checksumData,
	)
	if err == nil {
		t.Fatal("error is nil but we expect an error")
	}

	if err.Error() != test.expectedError.Error() {
		t.Errorf(
			"error '%s' is not expected error '%s'",
			err.Error(),
			test.expectedError.Error(),
		)
	}

	if testInventory.modified != test.modified {
		t.Errorf(
			"modified state incorrectly updated as '%t', expected: '%t'",
			testInventory.modified,
			test.modified,
		)
	}
}

func TestAddFileVersionErrors(t *testing.T) {
	for _, test := range inventoryTestVersionErrors {
		addFileTestVersionErrors(t, test)
	}
}
