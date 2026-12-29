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
	"context"
	"slices"

	"emperror.dev/errors"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfllogger"

	"io/fs"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

type ThumbnailMeta struct {
	Ext    string
	Width  uint64
	Height uint64
	Mime   string
}

type function struct {
	thumb   *engine
	command string
	args    []string
	timeout time.Duration
	title   string
	id      string
	pronoms []string
	mime    []*regexp.Regexp
	types   []string
}

func (f *function) Thumbnail(source string, dest string, width uint64, height uint64, logger ocfllogger.OCFLLogger) error {
	if f.thumb == nil {
		return errors.New("thumbnail function not initialized")
	}
	ctx, cancel := context.WithTimeout(context.Background(), f.timeout)
	defer cancel()
	var args []string
	for _, arg := range f.args {
		arg = strings.ReplaceAll(arg, "{source}", filepath.ToSlash(source))
		arg = strings.ReplaceAll(arg, "{destination}", filepath.ToSlash(dest))
		arg = strings.ReplaceAll(arg, "{background}", f.thumb.Background)
		arg = strings.ReplaceAll(arg, "{width}", strconv.FormatUint(width, 10))
		arg = strings.ReplaceAll(arg, "{height}", strconv.FormatUint(height, 10))
		args = append(args, arg)
	}
	logger.Debug().Msgf("%s %v", f.command, args)
	cmd := exec.CommandContext(ctx, f.command, args...)
	cmd.Dir = filepath.Dir(source)
	return errors.Wrapf(cmd.Run(), "cannot run command '%s %s'", f.command, strings.Join(args, " "))
}

func (f *function) GetID() string {
	return f.id
}

type engine struct {
	Functions  map[string]*function
	SourceFS   fs.FS
	Background string
}

func (m *engine) GetFunctionByName(name string) (*function, error) {
	if f, ok := m.Functions[strings.ToLower(name)]; ok {
		return f, nil
	}
	return nil, errors.Errorf("Thumbnail.Function.%s does not exist", name)
}

func (m *engine) GetFunctionByPronom(pronom string) (*function, error) {
	for _, f := range m.Functions {
		if slices.Contains(f.pronoms, pronom) {
			return f, nil
		}
	}
	return nil, errors.Errorf("Thumbnail.Source.%s does not exist", pronom)
}

func (m *engine) GetFunctionByMimetype(mime string) (*function, error) {
	for _, f := range m.Functions {
		for _, re := range f.mime {
			if re.MatchString(mime) {
				return f, nil
			}
		}
	}
	return nil, errors.Errorf("Thumbnail.Source.%s does not exist", mime)
}

func (m *engine) GetFunctionByType(mediaType string) (*function, error) {
	mediaType = strings.ToLower(strings.TrimSpace(mediaType))
	if mediaType == "" {
		return nil, errors.New("Thumbnail.Type is empty")
	}
	for _, f := range m.Functions {
		if slices.Contains(f.types, mediaType) {
			return f, nil
		}
	}
	return nil, errors.Errorf("Thumbnail.Type.%s does not exist", mediaType)
}

func (m *engine) SetSourceFS(fs fs.FS) {
	m.SourceFS = fs
}
