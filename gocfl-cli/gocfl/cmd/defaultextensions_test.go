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

package cmd

import (
	"io/fs"
	"testing"
)

func TestParseSelectedExtensions(t *testing.T) {
	all, want := parseSelectedExtensions([]string{" initial ", "*", "NNNN-indexer"})
	if !all || want != nil {
		t.Fatalf("expected includeAll=true, want=nil; got includeAll=%v, want=%v", all, want)
	}

	all, want = parseSelectedExtensions([]string{" initial ", "", "NNNN-indexer"})
	if all {
		t.Fatalf("expected includeAll=false")
	}
	if len(want) != 2 {
		t.Fatalf("expected 2 entries, got %d: %v", len(want), want)
	}
	if _, ok := want["initial"]; !ok {
		t.Fatalf("expected 'initial' in want")
	}
	if _, ok := want["NNNN-indexer"]; !ok {
		t.Fatalf("expected 'NNNN-indexer' in want")
	}
}

func TestBuildDefaultExtensionFS_ExplicitAndScopeSeparation(t *testing.T) {
	srFS, err := buildDefaultExtensionFS("storageroot", []string{"initial", "0011-direct-clean-path-layout"}, nil)
	if err != nil {
		t.Fatalf("buildDefaultExtensionFS storageroot failed: %v", err)
	}
	if _, err := fs.Stat(srFS, "initial/config.json"); err != nil {
		t.Errorf("expected initial/config.json in storageroot FS: %v", err)
	}
	if _, err := fs.Stat(srFS, "0011-direct-clean-path-layout/config.json"); err != nil {
		t.Errorf("expected 0011-direct-clean-path-layout/config.json in storageroot FS: %v", err)
	}
	if _, err := fs.Stat(srFS, "NNNN-indexer/config.json"); err == nil {
		t.Errorf("did not expect NNNN-indexer/config.json in storageroot FS")
	}
	if _, err := fs.Stat(srFS, "NNNN-gocfl-extension-manager/config.json"); err == nil {
		t.Errorf("did not expect unselected NNNN-gocfl-extension-manager/config.json in storageroot FS")
	}

	objFS, err := buildDefaultExtensionFS("object", []string{"initial", "NNNN-indexer", "0006-flat-omit-prefix-storage-layout"}, nil)
	if err != nil {
		t.Fatalf("buildDefaultExtensionFS object failed: %v", err)
	}
	if _, err := fs.Stat(objFS, "initial/config.json"); err != nil {
		t.Errorf("expected initial/config.json in object FS: %v", err)
	}
	if _, err := fs.Stat(objFS, "NNNN-indexer/config.json"); err != nil {
		t.Errorf("expected NNNN-indexer/config.json in object FS: %v", err)
	}
	// 0006-flat-omit-prefix-storage-layout is storageroot-only
	if _, err := fs.Stat(objFS, "0006-flat-omit-prefix-storage-layout/config.json"); err == nil {
		t.Errorf("did not expect storageroot-only 0006-flat-omit-prefix-storage-layout in object FS")
	}
}

func TestBuildDefaultExtensionFS_Wildcard(t *testing.T) {
	srFS, err := buildDefaultExtensionFS("storageroot", []string{"*"}, nil)
	if err != nil {
		t.Fatalf("buildDefaultExtensionFS storageroot '*' failed: %v", err)
	}
	srEntries, err := fs.ReadDir(srFS, ".")
	if err != nil {
		t.Fatalf("ReadDir storageroot '*' failed: %v", err)
	}
	if len(srEntries) < 10 {
		t.Errorf("expected at least 10 storageroot default extensions for '*', got %d", len(srEntries))
	}

	objFS, err := buildDefaultExtensionFS("object", []string{"*"}, nil)
	if err != nil {
		t.Fatalf("buildDefaultExtensionFS object '*' failed: %v", err)
	}
	objEntries, err := fs.ReadDir(objFS, ".")
	if err != nil {
		t.Fatalf("ReadDir object '*' failed: %v", err)
	}
	if len(objEntries) < 10 {
		t.Errorf("expected at least 10 object default extensions for '*', got %d", len(objEntries))
	}
}

func TestBuildDefaultExtensionFS_Empty(t *testing.T) {
	emptyFS, err := buildDefaultExtensionFS("object", nil, nil)
	if err != nil {
		t.Fatalf("buildDefaultExtensionFS empty failed: %v", err)
	}
	entries, err := fs.ReadDir(emptyFS, ".")
	if err != nil {
		t.Fatalf("ReadDir empty failed: %v", err)
	}
	if len(entries) != 0 {
		t.Errorf("expected empty FS, got %d entries", len(entries))
	}
}

func TestProfileFlagAvailability(t *testing.T) {
	for _, cmd := range []struct {
		name string
		has  bool
	}{
		{"init", true},
		{"create", true},
		{"add", true},
		{"initconfig", true},
		{"validate", false},
		{"stat", false},
		{"extract", false},
	} {
		sub, _, err := rootCmd.Find([]string{cmd.name})
		if err != nil {
			t.Fatalf("command %q not found: %v", cmd.name, err)
		}
		f := sub.Flags().Lookup("profile")
		if cmd.has && f == nil {
			t.Errorf("expected command %q to define --profile flag", cmd.name)
		}
		if !cmd.has && f != nil {
			t.Errorf("did not expect command %q to define --profile flag", cmd.name)
		}
	}
}
