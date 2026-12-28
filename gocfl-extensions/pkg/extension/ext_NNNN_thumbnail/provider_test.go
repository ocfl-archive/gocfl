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
	"testing"

	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfllogger"
	"github.com/stretchr/testify/require"
)

func TestRegisterImageThumbnailProvider(t *testing.T) {
	imageThumbnailProviderMu.Lock()
	orig := imageThumbnailProvider
	imageThumbnailProvider = nil
	imageThumbnailProviderMu.Unlock()
	t.Cleanup(func() {
		imageThumbnailProviderMu.Lock()
		imageThumbnailProvider = orig
		imageThumbnailProviderMu.Unlock()
	})

	require.Nil(t, registeredImageThumbnailProvider())

	err := RegisterImageThumbnailProvider(ImageThumbnailProvider{})
	require.Error(t, err)

	err = RegisterImageThumbnailProvider(ImageThumbnailProvider{
		ID: "test-provider",
		Thumbnail: func(io.Reader, string, uint64, uint64, ocfllogger.OCFLLogger) ([]byte, error) {
			return []byte("thumb"), nil
		},
	})
	require.NoError(t, err)

	err = RegisterImageThumbnailProvider(ImageThumbnailProvider{
		ID: "duplicate-provider",
		Thumbnail: func(io.Reader, string, uint64, uint64, ocfllogger.OCFLLogger) ([]byte, error) {
			return []byte("other"), nil
		},
	})
	require.Error(t, err)

	p := registeredImageThumbnailProvider()
	require.NotNil(t, p)
	require.Equal(t, "test-provider", p.ID)
}
