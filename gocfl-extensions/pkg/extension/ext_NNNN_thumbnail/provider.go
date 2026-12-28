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
	"io"
	"sync"

	"emperror.dev/errors"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfllogger"
)

// ImageThumbnailProvider contains the optional in-process image thumbnail
// generator supplied by an optional module (such as github.com/ocfl-archive/gocfl/gocfl-extensions/govips/v4).
type ImageThumbnailProvider struct {
	ID        string
	Thumbnail func(reader io.Reader, targetExt string, width, height uint64, logger ocfllogger.OCFLLogger) ([]byte, error)
}

var (
	imageThumbnailProviderMu sync.RWMutex
	imageThumbnailProvider   *ImageThumbnailProvider
)

// RegisterImageThumbnailProvider registers an optional in-process provider that replaces
// the default native Go image decoder/resizer during streaming thumbnail generation.
func RegisterImageThumbnailProvider(provider ImageThumbnailProvider) error {
	if provider.Thumbnail == nil {
		return errors.New("incomplete image thumbnail provider")
	}

	imageThumbnailProviderMu.Lock()
	defer imageThumbnailProviderMu.Unlock()
	if imageThumbnailProvider != nil {
		return errors.New("image thumbnail provider already registered")
	}
	imageThumbnailProvider = &provider
	return nil
}

func registeredImageThumbnailProvider() *ImageThumbnailProvider {
	imageThumbnailProviderMu.RLock()
	defer imageThumbnailProviderMu.RUnlock()
	return imageThumbnailProvider
}
