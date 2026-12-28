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

package objectimpl

import (
	"context"
	"regexp"
	"strings"

	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/factory"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/inventory"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/object"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfllogger"
)

// Validator20Config holds the configuration for the OCFL 2.0 validator.
type Validator20Config struct{}

// NewObjectBaseValidator20 creates a new instance of an OCFL 2.0 object validator.
// It supports zipped version folders by overriding the getVersionFS mechanism.
func NewObjectBaseValidator20(ctx context.Context, fact factory.Object, conf any, logger ocfllogger.OCFLLogger) object.Validator {
	validatorConfig, ok := conf.(*Validator20Config)
	if conf != nil && !ok {
		logger.Error().Msg("invalid config type for validator")
	}
	val := &validator20{
		validator: &validator{
			ctx:                ctx,
			factory:            fact,
			logger:             logger.With("task", "validator"),
			config:             (*ValidatorConfig)(validatorConfig),
			allowedFilesRegexp: allowedFilesRegexp20,
			allowedDirsRegexp:  allowedDirsRegexp,
			versionFSMap:       fact.NewVersionFSMap(ctx),
		},
		config: validatorConfig,
	}
	val.getVersion = val._getVersion
	return val
}

type validator20 struct {
	*validator
	config *Validator20Config
}

func (val *validator20) _getVersion(name string) *inventory.VersionNumber {
	vn := inventory.NewVersionNumber().WithString(strings.TrimSuffix(name, ".zip"))
	if vn.Int() == 0 {
		return nil
	}
	return vn
}

// WithObject attaches an OCFL object to the validator.
func (val *validator20) WithObject(o object.Object) object.Validator {
	val.validator.WithObject(o)
	return val
}

// allowedFilesRegexp20 matches the filenames allowed in an OCFL object's root or version directory.
var allowedFilesRegexp20 = regexp.MustCompile(`^(inventory.json(\.sha512|\.sha384|\.sha256|\.sha1|\.md5)?|v[0-9]+\.zip(\.sha512|\.sha384|\.sha256|\.sha1|\.md5)?|0=ocfl_object_[0-9]+\.[0-9]+)$`)

var _ object.Validator = (*validator20)(nil)
