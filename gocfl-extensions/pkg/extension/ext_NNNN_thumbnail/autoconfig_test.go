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

package ext_NNNN_thumbnail

import (
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfllogger"
)

func TestThumbnailAutoconfig(t *testing.T) {
	conf := &ConfigThumbnail{}
	mini, err := Autoconfig(conf, map[string]string{}, nil)
	if err != nil {
		t.Fatalf("Autoconfig failed: %v", err)
	}
	if mini == nil {
		t.Fatalf("expected non-nil miniConfig")
	}
}

func TestThumbnailInitConfig(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "thumb_init_test_*")
	if err != nil {
		t.Fatalf("cannot create temp dir: %v", err)
	}
	defer func(path string) {
		err := os.RemoveAll(path)
		if err != nil {

		}
	}(tmpDir)

	conf := &ConfigThumbnail{}
	scriptFolder := filepath.Join(tmpDir, "scripts")
	newConf, mini, err := InitConfig(conf, scriptFolder, nil)
	if err != nil {
		t.Fatalf("InitConfig failed: %v", err)
	}
	if newConf == nil {
		t.Fatalf("expected non-nil newConf")
	}
	if mini == nil {
		t.Fatalf("expected non-nil mini")
	}
}

func TestFormatScriptCommand(t *testing.T) {
	script := "pdf2thumb.sh"
	scriptPath := "/tmp/my scripts/pdf2thumb.sh"
	fnCommand := "pdf2thumb.sh -Source {source} -Destination {destination}"

	unixCmd := formatScriptCommand("linux", script, scriptPath, fnCommand)
	expectedUnix := "bash -c " + quoteShellArg(quoteShellArg(scriptPath)+" -Source {source} -Destination {destination}")
	if unixCmd != expectedUnix {
		t.Fatalf("unexpected unix command:\ngot:  %s\nwant: %s", unixCmd, expectedUnix)
	}

	winScript := "pdf2thumb.ps1"
	winPath := `C:\tmp\my scripts\pdf2thumb.ps1`
	winFnCmd := "pdf2thumb.ps1 -Source {source} -Destination {destination}"
	winCmd := formatScriptCommand("windows", winScript, winPath, winFnCmd)
	expectedWin := `powershell -File "C:/tmp/my scripts/pdf2thumb.ps1" -Source {source} -Destination {destination}`
	if winCmd != expectedWin {
		t.Fatalf("unexpected windows command:\ngot:  %s\nwant: %s", winCmd, expectedWin)
	}
}

func TestThumbnailAutoconfigWithGoVipsProvider(t *testing.T) {
	imageThumbnailProviderMu.Lock()
	orig := imageThumbnailProvider
	imageThumbnailProvider = &ImageThumbnailProvider{
		ID: "test-govips",
		Thumbnail: func(io.Reader, string, uint64, uint64, ocfllogger.OCFLLogger) ([]byte, error) {
			return []byte("thumb"), nil
		},
	}
	imageThumbnailProviderMu.Unlock()
	t.Cleanup(func() {
		imageThumbnailProviderMu.Lock()
		imageThumbnailProvider = orig
		imageThumbnailProviderMu.Unlock()
	})

	conf := &ConfigThumbnail{}
	_, notices, err := autoconfigWithNotices(conf, map[string]string{}, nil)
	if err != nil {
		t.Fatalf("autoconfigWithNotices failed: %v", err)
	}
	if _, ok := conf.Function["Images"]; ok {
		t.Errorf("expected Images function to be removed when govips provider is active")
	}
	if _, ok := conf.Function["CR2"]; ok {
		t.Errorf("expected CR2 function to be removed when govips provider is active")
	}
	foundInfo := false
	for _, n := range notices {
		if n.Component == "govips" && n.Level == "info" {
			foundInfo = true
		}
		if (n.Component == "function.images" || n.Component == "function.cr2") && n.Level == "warning" {
			t.Errorf("unexpected warning notice for %s when govips is active: %+v", n.Component, n)
		}
	}
	if !foundInfo {
		t.Errorf("expected info notice for govips, got: %+v", notices)
	}
}
