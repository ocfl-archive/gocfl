package ext_NNNN_thumbnail

import (
	"os"
	"path/filepath"
	"testing"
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
