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
	"os"
	"regexp"
	"runtime"
	"strings"
	"time"
	"unicode"

	"emperror.dev/errors"
	"github.com/google/shlex"
)

// splitCommand splits a command string into executable and arguments.
// On Windows it preserves backslashes in paths (instead of treating them as
// POSIX escapes) and resolves unquoted executable paths containing spaces
// (such as "C:\Program Files\ffmpeg\bin\ffmpeg.exe") when the path exists on disk.
func splitCommand(command string) ([]string, error) {
	if runtime.GOOS != "windows" {
		return shlex.Split(command)
	}
	return splitWindowsCommand(command)
}

func splitWindowsCommand(command string) ([]string, error) {
	var parts []string
	var cur strings.Builder
	inQuote := rune(0)
	inToken := false

	runes := []rune(command)
	for i := 0; i < len(runes); i++ {
		r := runes[i]
		if inQuote != 0 {
			if r == inQuote {
				inQuote = 0
				continue
			}
			cur.WriteRune(r)
			continue
		}
		if r == '"' || r == '\'' {
			inQuote = r
			inToken = true
			continue
		}
		if unicode.IsSpace(r) {
			if inToken {
				parts = append(parts, cur.String())
				cur.Reset()
				inToken = false
			}
			continue
		}
		cur.WriteRune(r)
		inToken = true
	}
	if inQuote != 0 {
		return nil, errors.Errorf("unterminated quote in command %q", command)
	}
	if inToken {
		parts = append(parts, cur.String())
	}
	if len(parts) <= 1 {
		return parts, nil
	}
	if _, err := os.Stat(parts[0]); err == nil {
		return parts, nil
	}
	// Handle unquoted Windows executable paths containing spaces.
	candidate := parts[0]
	for i := 1; i < len(parts); i++ {
		candidate += " " + parts[i]
		if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
			return append([]string{candidate}, parts[i+1:]...), nil
		}
	}
	return parts, nil
}

func getThumbnails(conf *ConfigThumbnail) (*engine, error) {
	if conf == nil {
		return nil, errors.New("thumbnail configuration is nil")
	}
	m := &engine{
		Functions:  map[string]*function{},
		Background: conf.Background,
	}

	for name, fn := range conf.Function {
		parts, err := splitCommand(fn.Command)
		if err != nil {
			return nil, errors.Wrapf(err, "cannot parse Thumbnail.Function.%s", name)
		}
		if len(parts) < 1 {
			return nil, errors.Errorf("Thumbnail.Function.%s is empty", name)
		}
		timeout := fn.Timeout
		var mimeRes []*regexp.Regexp
		for _, mime := range fn.Mime {
			re, err := regexp.Compile(mime)
			if err != nil {
				return nil, errors.Wrapf(err, "cannot parse Migration.Function.%s", name)
			}
			mimeRes = append(mimeRes, re)
		}
		var pronoms []string
		for _, pro := range fn.Pronoms {
			pronoms = append(pronoms, strings.TrimSpace(pro))
		}
		var types []string
		for _, t := range fn.Types {
			if normalized := strings.ToLower(strings.TrimSpace(t)); normalized != "" {
				types = append(types, normalized)
			}
		}
		m.Functions[name] = &function{
			thumb:   m,
			title:   fn.Title,
			id:      fn.ID,
			command: parts[0],
			args:    parts[1:],
			timeout: time.Duration(timeout),
			pronoms: pronoms,
			mime:    mimeRes,
			types:   types,
		}
	}
	return m, nil
}
