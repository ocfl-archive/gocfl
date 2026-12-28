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

//go:build imagick && !govips && cgo

package ext_NNNN_thumbnail

import (
	"fmt"
	"io"
	"slices"
	"strings"

	"emperror.dev/errors"
	objecttypes "github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/object"
	"gopkg.in/gographics/imagick.v3/imagick"
)

func (thumb *Thumbnail) StreamObject(object objecttypes.Object, reader io.Reader, stateFiles []string, dest string) error {
	if len(stateFiles) == 0 {
		return errors.Errorf("no state files for object '%s'", object.GetID())
	}
	if !slices.Contains([]string{"png", "jpeg"}, strings.ToLower(thumb.ThumbnailConfig.Ext)) {
		thumb.logger.Info().Msgf("unsupported target image format '%s'", thumb.ThumbnailConfig.Ext)
		return nil
	}
	inventory := object.GetInventory()
	head := inventory.GetHead()
	if _, ok := thumb.counter[head]; !ok {
		thumb.counter[head] = 0
	}
	if _, ok := thumb.streamInfo[head]; !ok {
		thumb.streamInfo[head] = map[string]*ThumbnailResult{}
	}
	infoName := fmt.Sprintf("%s/content/%s", head, stateFiles[0])
	if _, ok := thumb.streamInfo[head][infoName]; ok {
		thumb.logger.Info().Msgf("thumbnail for '%s' already created", stateFiles[0])
		return nil
	}
	//ext := filepath.Ext(stateFiles[0])

	imgBytes, err := io.ReadAll(reader)
	if err != nil {
		return errors.Wrap(err, "cannot read image")
	}

	mw := imagick.NewMagickWand()
	defer mw.Destroy()

	if err := mw.ReadImageBlob(imgBytes); err != nil {
		thumb.logger.Info().Msgf("cannot decode image '%s': %v", stateFiles[0], err)
		return nil
	}
	imgBytes = nil // free memory
	width, height, err := mw.GetSize()
	if err != nil {
		thumb.logger.Info().Msgf("cannot get image size of '%s': %v", stateFiles[0], err)
		return nil
	}
	if width == 0 || height == 0 {
		thumb.logger.Info().Msgf("image '%s' has zero size", stateFiles[0])
		return nil
	}
	thumb.logger.Info().Msgf("image '%s' format: %s, size: %d x %d", stateFiles[0], mw.GetFormat(), width, height)

	rectAspect := width / height
	thumbAspect := uint(thumb.Width) / uint(thumb.Height)
	newHeight := uint(thumb.Height)
	newWidth := uint(thumb.Width)
	if rectAspect > thumbAspect {
		newHeight = uint(height * uint(thumb.Width) / width)
	} else {
		newWidth = uint(width * uint(thumb.Height) / height)
	}

	if err := mw.ResizeImage(newWidth, newHeight, imagick.FILTER_LANCZOS); err != nil {
		thumb.logger.Info().Msgf("cannot resize image '%s': %v", stateFiles[0], err)
		return nil
	}

	if err := mw.SetImageFormat(thumb.ThumbnailConfig.Ext); err != nil {
		thumb.logger.Info().Msgf("cannot set image '%s' format '%s': %v", stateFiles[0], thumb.ThumbnailConfig.Ext, err)
		return nil
	}
	mw.ResetIterator()
	imgBytes = mw.GetImageBlob()

	fsys := object.GetFS()
	if fsys == nil {
		return errors.New("no filesystem set")
	}

	thumb.counter[head]++
	targetFile, digest, err := thumb.storeThumbnail(object, head, io.NopCloser(strings.NewReader(string(imgBytes))))
	if err != nil {
		return errors.Wrap(err, "cannot store thumbnail")
	}
	imgBytes = nil // free memory

	thumb.logger.Info().Msgf("thumbnail stored: %s", targetFile)
	ml := &ThumbnailResult{
		//SourceDigest: cs,
		Filename:    targetFile,
		Ext:         thumb.ThumbnailConfig.Ext,
		Error:       "",
		ID:          "internal imagick",
		ThumbDigest: digest,
	}
	thumb.streamInfo[head][infoName] = ml
	return nil
}
