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

package ext_0011_direct_clean_path_layout

import (
	"emperror.dev/errors"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/extension"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfllogger"
)

// fallback for object with unregigered naming

const LegacyDirectCleanName = "NNNN-direct-clean-path-layout"

func init() {
	extension.RegisterExtensionStorageRoot(LegacyDirectCleanName, NewLegacyDirectClean, nil, &DirectCleanDoc)
	extension.RegisterExtensionObject(LegacyDirectCleanName, NewLegacyDirectClean, nil, &DirectCleanDoc)
}

func NewLegacyDirectClean() (extension.Extension, error) {
	sl, err := NewDirectClean()
	if err == nil {
		return &LegacyDirectClean{sl.(*DirectClean)}, nil
	}
	return nil, errors.WithStack(err)
}

type LegacyDirectClean struct {
	*DirectClean
}

func (sl *LegacyDirectClean) WithLogger(logger ocfllogger.OCFLLogger) extension.Extension {
	sl.DirectClean.WithLogger(logger)
	return sl
}

func (sl *LegacyDirectClean) IsRegistered() bool {
	return false
}
func (sl *LegacyDirectClean) GetName() string { return LegacyDirectCleanName }
func (sl *LegacyDirectClean) GetConfig() any {
	return sl.DirectCleanConfig
}
