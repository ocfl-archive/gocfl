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

package ext_NNNN_migration

import (
	"context"
	"fmt"
	"io/fs"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"emperror.dev/errors"
)

type Strategy string

const (
	StrategyReplace Strategy = "replace"
	StrategyAdd     Strategy = "add"
	StrategyFolder  Strategy = "folder"
)

var Strategies = map[string]Strategy{
	"replace": StrategyReplace,
	"add":     StrategyAdd,
	"folder":  StrategyFolder,
}

type function struct {
	command  string
	args     []string
	Strategy Strategy
	regexp   *regexp.Regexp
	replace  string
	timeout  time.Duration
	title    string
	id       string
	pronoms  []string
}

var migrationVersionRegexp = regexp.MustCompile(`^([^.]+)\.(.+)$`)

func (f *function) GetDestinationName(src string, head string, isMigrated bool) string {
	dest := f.regexp.ReplaceAllString(src, f.replace)
	if f.Strategy == StrategyFolder {
		if isMigrated {
			parts := migrationVersionRegexp.FindStringSubmatch(filepath.Base(src))
			if len(parts) < 3 {
				return ""
			}
			dest = filepath.ToSlash(filepath.Join(filepath.Dir(src), fmt.Sprintf("%s.%s", head, parts[2])))
		} else {
			dest = filepath.ToSlash(filepath.Join(src, fmt.Sprintf("%s.%s", head, dest)))
		}
	}
	return dest
}

func (f *function) Migrate(source string, dest string) error {
	ctx, cancel := context.WithTimeout(context.Background(), f.timeout)
	defer cancel()
	var args []string
	for _, arg := range f.args {
		//		arg = strings.ReplaceAll(arg, "{source}", filepath.Base(source))
		//		arg = strings.ReplaceAll(arg, "{destination}", filepath.Base(dest))
		arg = strings.ReplaceAll(arg, "{source}", filepath.ToSlash(source))
		arg = strings.ReplaceAll(arg, "{destination}", filepath.ToSlash(dest))

		args = append(args, arg)
	}
	cmd := exec.CommandContext(ctx, f.command, args...)
	cmd.Dir = filepath.Dir(source)
	return errors.Wrapf(cmd.Run(), "cannot run command '%s %s'", f.command, strings.Join(args, " "))
}

func (f *function) GetID() string {
	return f.id
}

type migration struct {
	Functions map[string]*function
	//Sources   map[string]string
	SourceFS fs.FS
}

func (m *migration) GetFunctionByName(name string) (*function, error) {
	if f, ok := m.Functions[strings.ToLower(name)]; ok {
		return f, nil
	}
	return nil, errors.Errorf("Migration.Function.%s does not exist", name)
}

func (m *migration) GetFunctionByPronom(pronom string) (*function, error) {
	for _, f := range m.Functions {
		if slices.Contains(f.pronoms, pronom) {
			return f, nil
		}
	}
	return nil, errors.Errorf("Migration.Source.%s does not exist", pronom)
}

func (m *migration) SetSourceFS(fs fs.FS) {
	m.SourceFS = fs
}
