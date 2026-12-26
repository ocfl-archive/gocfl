package objectimpl

import (
	"context"

	"github.com/ocfl-archive/gocfl/gocfl-core/pkg/ocfl/factory"
	"github.com/ocfl-archive/gocfl/gocfl-core/pkg/ocfl/object"
	"github.com/ocfl-archive/gocfl/gocfl-core/pkg/ocfllogger"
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
