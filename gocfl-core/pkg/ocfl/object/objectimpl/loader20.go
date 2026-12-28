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

	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/factory"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/object"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfllogger"
)

func NewLoader20(ctx context.Context, factory factory.Object, config any, logger ocfllogger.OCFLLogger) *Loader20 {
	return &Loader20{
		Loader: NewLoader(ctx, factory, config, logger),
	}
}

type Loader20 struct {
	*Loader
}

func (l *Loader20) WithObject(o object.Object) object.Loader {
	l.Loader.WithObject(o)
	return l
}

var _ object.Loader = (*Loader20)(nil)
