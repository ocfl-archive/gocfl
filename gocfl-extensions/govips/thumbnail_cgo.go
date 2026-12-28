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

//go:build cgo && govips

package govips

import (
	"io"
	"strings"
	"sync"

	"emperror.dev/errors"
	"github.com/davidbyttow/govips/v2/vips"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfllogger"
	"github.com/ocfl-archive/gocfl/gocfl-extensions/v4/pkg/extension/ext_NNNN_thumbnail"
)

var (
	vipsStartupOnce sync.Once
	vipsStartupErr  error
)

func ensureVipsStarted() error {
	vipsStartupOnce.Do(func() {
		vipsStartupErr = vips.Startup(nil)
	})
	if vipsStartupErr != nil {
		return errors.Wrap(vipsStartupErr, "govips failed to start libvips")
	}
	return nil
}

// GenerateThumbnail creates a resized PNG or JPEG thumbnail from reader using libvips via govips.
func GenerateThumbnail(reader io.Reader, targetExt string, width, height uint64, logger ocfllogger.OCFLLogger) ([]byte, error) {
	ext := strings.ToLower(strings.TrimPrefix(targetExt, "."))
	switch ext {
	case "png", "jpeg", "jpg":
	default:
		return nil, errors.Errorf("unsupported target image format '%s'", targetExt)
	}
	if width == 0 || height == 0 {
		return nil, errors.Errorf("invalid thumbnail dimensions %dx%d", width, height)
	}

	data, err := io.ReadAll(reader)
	if err != nil {
		return nil, errors.Wrap(err, "cannot read image stream")
	}

	if err := ensureVipsStarted(); err != nil {
		return nil, err
	}
	img, err := vips.NewImageFromBuffer(data)
	if err != nil {
		return nil, errors.Wrap(err, "govips failed to load image stream")
	}
	defer img.Close()

	srcWidth := img.Width()
	srcHeight := img.Height()
	if srcWidth <= 0 || srcHeight <= 0 {
		return nil, errors.New("image has zero size")
	}

	if logger != nil {
		logger.Info().Msgf("image format: %s, size: %d x %d", img.Format().FileExt(), srcWidth, srcHeight)
	}

	rectAspect := float64(srcWidth) / float64(srcHeight)
	thumbAspect := float64(width) / float64(height)
	var scale float64
	if rectAspect > thumbAspect {
		scale = float64(width) / float64(srcWidth)
	} else {
		scale = float64(height) / float64(srcHeight)
	}

	if err := img.Resize(scale, vips.KernelLanczos3); err != nil {
		return nil, errors.Wrap(err, "cannot resize image")
	}

	var imgBytes []byte
	switch ext {
	case "png":
		imgBytes, _, err = img.ExportPng(vips.NewPngExportParams())
	case "jpeg", "jpg":
		imgBytes, _, err = img.ExportJpeg(vips.NewJpegExportParams())
	}
	if err != nil {
		return nil, errors.Wrapf(err, "cannot export thumbnail as '%s'", ext)
	}

	return imgBytes, nil
}

func init() {
	err := ext_NNNN_thumbnail.RegisterImageThumbnailProvider(ext_NNNN_thumbnail.ImageThumbnailProvider{
		ID:        "internal govips",
		Thumbnail: GenerateThumbnail,
	})
	if err != nil {
		panic(err)
	}
}
