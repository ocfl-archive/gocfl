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

	"github.com/ocfl-archive/filesystem/pkg/appendfs"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/factory"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/object"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfllogger"
)

type Extractor20Config struct{}

func NewExtractor20(ctx context.Context, fact factory.Object, conf any, logger ocfllogger.OCFLLogger) object.Extractor {
	extractorConfig, ok := conf.(*Extractor20Config)
	if conf != nil && !ok {
		logger.Error().Msg("invalid config type for extractor")
	}
	ext := &extractor20{
		extractor: &extractor{
			ctx:     ctx,
			factory: fact,
			logger:  logger.With("task", "extractor"),
			config:  (*ExtractorConfig)(extractorConfig),
		},
		config: extractorConfig,
	}
	ext.versionFSMap = fact.NewVersionFSMap(ctx)
	return ext
}

type extractor20 struct {
	*extractor
	config *Extractor20Config
}

func (ext *extractor20) WithObject(o object.Object) object.Extractor {
	ext.extractor.WithObject(o)
	return ext
}

func (ext *extractor20) WithDestFS(destFS appendfs.FS) object.Extractor {
	ext.extractor.WithDestFS(destFS)
	return ext
}

var _ object.Extractor = (*extractor20)(nil)
