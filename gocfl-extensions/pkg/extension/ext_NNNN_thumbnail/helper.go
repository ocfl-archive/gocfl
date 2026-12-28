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
	"regexp"
	"strings"
	"time"

	"emperror.dev/errors"
	"github.com/google/shlex"
)

func getThumbnails(conf *ConfigThumbnail) (*engine, error) {
	if conf == nil {
		return nil, errors.New("thumbnail configuration is nil")
	}
	m := &engine{
		Functions:  map[string]*function{},
		Background: conf.Background,
	}

	for name, fn := range conf.Function {
		parts, err := shlex.Split(fn.Command)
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
		m.Functions[name] = &function{
			thumb:   m,
			title:   fn.Title,
			id:      fn.ID,
			command: parts[0],
			args:    parts[1:],
			timeout: time.Duration(timeout),
			pronoms: pronoms,
			mime:    mimeRes,
		}
	}
	return m, nil
}
