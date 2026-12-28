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
	"bytes"
	"image"
	"image/jpeg"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
)

type concurrentThumbnailSample struct {
	data      []byte
	targetExt string
	expectFmt string
	thumbW    uint64
	thumbH    uint64
	expectW   int
	expectH   int
}

func buildConcurrentThumbnailSamples(t *testing.T, count int) []concurrentThumbnailSample {
	t.Helper()
	samples := make([]concurrentThumbnailSample, 0, count)
	for i := range count {
		if i%2 == 0 {
			samples = append(samples, concurrentThumbnailSample{
				data:      createTestPNG(t, 400, 200),
				targetExt: "png",
				expectFmt: "png",
				thumbW:    100,
				thumbH:    100,
				expectW:   100,
				expectH:   50,
			})
		} else {
			samples = append(samples, concurrentThumbnailSample{
				data:      createTestPNG(t, 200, 400),
				targetExt: "jpeg",
				expectFmt: "jpeg",
				thumbW:    100,
				thumbH:    100,
				expectW:   50,
				expectH:   100,
			})
		}
	}
	return samples
}

func TestGenerateThumbnail_Concurrent(t *testing.T) {
	const (
		workers    = 16
		iterations = 4
	)
	samples := buildConcurrentThumbnailSamples(t, workers)

	start := make(chan struct{})
	var wg sync.WaitGroup
	for w := range workers {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			<-start
			sample := samples[workerID]
			for range iterations {
				out, err := GenerateThumbnail(bytes.NewReader(sample.data), sample.targetExt, sample.thumbW, sample.thumbH, nil)
				assert.NoError(t, err)
				assert.NotEmpty(t, out)
				if err != nil || len(out) == 0 {
					continue
				}

				cfg, format, err := image.DecodeConfig(bytes.NewReader(out))
				assert.NoError(t, err)
				assert.Equal(t, sample.expectFmt, format)
				assert.Equal(t, sample.expectW, cfg.Width)
				assert.Equal(t, sample.expectH, cfg.Height)

				if sample.expectFmt == "jpeg" {
					_, err = jpeg.Decode(bytes.NewReader(out))
					assert.NoError(t, err)
				}
			}
		}(w)
	}
	close(start)
	wg.Wait()
}

func TestGenerateThumbnail_ConcurrentMixedValidAndInvalid(t *testing.T) {
	const (
		workers    = 16
		iterations = 3
	)
	validSrc := createTestPNG(t, 320, 160)

	start := make(chan struct{})
	var wg sync.WaitGroup
	for w := range workers {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			<-start
			for iter := range iterations {
				switch (workerID + iter) % 3 {
				case 0:
					out, err := GenerateThumbnail(bytes.NewReader(validSrc), "png", 80, 80, nil)
					assert.NoError(t, err)
					assert.NotEmpty(t, out)
				case 1:
					out, err := GenerateThumbnail(bytes.NewReader([]byte("not an image")), "png", 64, 64, nil)
					assert.Error(t, err)
					assert.Nil(t, out)
				case 2:
					out, err := GenerateThumbnail(bytes.NewReader(validSrc), "gif", 64, 64, nil)
					assert.Error(t, err)
					assert.Nil(t, out)
				}
			}
		}(w)
	}
	close(start)
	wg.Wait()
}
