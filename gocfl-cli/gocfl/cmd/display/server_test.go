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

package display

import (
	"bytes"
	"html/template"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"testing"
	"time"

	"github.com/Masterminds/sprig/v3"
	"github.com/dustin/go-humanize"
	"github.com/gin-contrib/multitemplate"
	"github.com/gin-gonic/gin"
	"github.com/ocfl-archive/gocfl/gocfl-cli/v4/data/displaydata"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfl/inventory"
	"github.com/ocfl-archive/gocfl/gocfl-extensions/v4/pkg/extension/ext_NNNN_content_subpath"
	"github.com/ocfl-archive/gocfl/gocfl-extensions/v4/pkg/extension/ext_NNNN_indexer"
	"github.com/ocfl-archive/indexer/v3/pkg/indexer"
	"github.com/stretchr/testify/require"
)

func TestNewServer_HTTPAddr(t *testing.T) {
	tests := []struct {
		name         string
		addr         string
		urlExt       string
		expectedAddr string
	}{
		{
			name:         "empty host fallback to localhost",
			addr:         ":8080",
			urlExt:       "",
			expectedAddr: "http://localhost:8080",
		},
		{
			name:         "0.0.0.0 host fallback to localhost",
			addr:         "0.0.0.0:9090",
			urlExt:       "",
			expectedAddr: "http://localhost:9090",
		},
		{
			name:         "specific host",
			addr:         "127.0.0.1:8080",
			urlExt:       "",
			expectedAddr: "http://127.0.0.1:8080",
		},
		{
			name:         "hostname",
			addr:         "example.com:443",
			urlExt:       "",
			expectedAddr: "http://example.com:443",
		},
		{
			name:         "scheme from urlExt",
			addr:         ":8443",
			urlExt:       "https://my-domain.org:8443",
			expectedAddr: "https://localhost:8443",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var u *url.URL
			if tt.urlExt != "" {
				var err error
				u, err = url.Parse(tt.urlExt)
				require.NoError(t, err)
			}
			srv, err := NewServer(nil, nil, "test-service", tt.addr, u, nil, nil, "", "test-id", nil, nil, nil)
			require.NoError(t, err)
			require.NotNil(t, srv)
			require.Equal(t, tt.expectedAddr, srv.HTTPAddr)
			require.Equal(t, tt.expectedAddr, srv.GetHTTPAddr())
			require.Equal(t, tt.expectedAddr, srv.GetAddr())
		})
	}
}

func TestObjectTemplate_AreaStats(t *testing.T) {
	funcMap := sprig.FuncMap()
	funcMap["basename"] = func(str string) string {
		return filepath.Base(str)
	}
	funcMap["PathEscape"] = func(str string) string {
		return url.PathEscape(str)
	}
	funcMap["humanizeBytes"] = func(size uint64) string {
		return humanize.Bytes(size)
	}
	funcMap["humanizeTime"] = func(t time.Time) string {
		return t.Format("2006-01-02 15:04:05")
	}

	tpl, err := template.New("object.gohtml").Funcs(funcMap).ParseFS(displaydata.TemplateRoot, "templates/object.gohtml")
	require.NoError(t, err)

	areaStats := []*AreaStats{
		{
			Name:           "",
			Path:           "",
			Description:    "Default Area",
			NumFiles:       5,
			DifferentFiles: 3,
			Size:           1024,
			SizeStr:        "1.0 kB",
			NoSizeFiles:    0,
			MimeTypes:      map[string]int{"text/plain": 2, "image/jpeg": 1},
			Pronoms:        map[string]int{"fmt/1": 2},
		},
		{
			Name:           "metadata",
			Path:           "metadata",
			Description:    "Metadata files",
			NumFiles:       2,
			DifferentFiles: 2,
			Size:           512,
			SizeStr:        "512 B",
			NoSizeFiles:    0,
			MimeTypes:      map[string]int{"application/json": 2},
			Pronoms:        map[string]int{"fmt/817": 2},
		},
	}

	params := map[string]any{
		"title":          "gocfl",
		"id":             "test-obj-1",
		"versions":       map[string]any{},
		"differentFiles": 5,
		"numFiles":       7,
		"size":           "1.5 kB",
		"noSizeFiles":    0,
		"mimeTypes":      map[string]int{"text/plain": 2, "image/jpeg": 1, "application/json": 2},
		"pronoms":        map[string]int{"fmt/1": 2, "fmt/817": 2},
		"areaStats":      areaStats,
	}

	var buf bytes.Buffer
	err = tpl.Execute(&buf, params)
	require.NoError(t, err)

	htmlOut := buf.String()
	require.Contains(t, htmlOut, "Default Area")
	require.Contains(t, htmlOut, "Metadata files")
	require.Contains(t, htmlOut, "metadata")
	require.Contains(t, htmlOut, "fmt/817")
	require.Contains(t, htmlOut, "application/json")
	require.Contains(t, htmlOut, `href="../../static/css/tailwind.min.css"`)
	require.Contains(t, htmlOut, `href="../../static/css/daisyui.min.css"`)
	require.Contains(t, htmlOut, `href="../../object/id/test-obj-1/manifest"`)
	require.Contains(t, htmlOut, `src="../../static/js/htmx-4.0.js"`)
	require.NotContains(t, htmlOut, `href="/static/`)
	require.NotContains(t, htmlOut, `href="/object/`)
	require.NotContains(t, htmlOut, `src="/static/`)
}

func TestServer_DisplayObjectRoute(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	mt := multitemplate.New()
	funcMap := sprig.FuncMap()
	funcMap["basename"] = func(str string) string { return filepath.Base(str) }
	funcMap["PathEscape"] = func(str string) string { return url.PathEscape(str) }
	funcMap["humanizeBytes"] = func(size uint64) string { return humanize.Bytes(size) }
	funcMap["humanizeTime"] = func(t time.Time) string { return t.Format("2006-01-02 15:04:05") }

	tpl, err := template.New("object.gohtml").Funcs(funcMap).ParseFS(displaydata.TemplateRoot, "templates/object.gohtml")
	require.NoError(t, err)
	mt.Add("object.gohtml", tpl)
	r.HTMLRender = mt

	srv := &Server{
		templateFS: displaydata.TemplateRoot,
		metadata: &inventory.Metadata{
			ID: "test-object-area",
			Extension: map[string]any{
				ext_NNNN_content_subpath.ContentSubPathName: map[string]ext_NNNN_content_subpath.ContentSubPathEntry{
					"master":      {Path: "data/master", Description: "Master Files"},
					"derivatives": {Path: "data/derivatives", Description: "Derivative Files"},
					"unused":      {Path: "data/unused", Description: "Unused Empty Area"},
				},
			},
			Files: map[string]*inventory.FileMetadata{
				"hash1": {
					InternalName: []string{"v1/content/data/master/file1.tif"},
					Extension: map[string]any{
						ext_NNNN_content_subpath.ContentSubPathName: []string{"master"},
						ext_NNNN_indexer.IndexerName: &indexer.ResultV2{
							Size:     1000,
							Mimetype: "image/tiff",
							Pronom:   "fmt/353",
						},
					},
				},
				"hash2": {
					InternalName: []string{"v1/content/data/derivatives/file1.jpg"},
					Extension: map[string]any{
						ext_NNNN_content_subpath.ContentSubPathName: []string{"derivatives"},
						ext_NNNN_indexer.IndexerName: &indexer.ResultV2{
							Size:     200,
							Mimetype: "image/jpeg",
							Pronom:   "fmt/43",
						},
					},
				},
			},
		},
	}

	r.GET("/object/test", srv.displayObject)

	req := httptest.NewRequest(http.MethodGet, "/object/test", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	body := w.Body.String()
	require.Contains(t, body, "Master Files")
	require.Contains(t, body, "Derivative Files")
	require.NotContains(t, body, "Unused Empty Area")
	require.Contains(t, body, "image/tiff")
	require.Contains(t, body, "image/jpeg")
	require.Contains(t, body, "fmt/353")
	require.Contains(t, body, "fmt/43")
}

func TestServer_DisplayObjectRoute_NoSubPathExtension(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	mt := multitemplate.New()
	funcMap := sprig.FuncMap()
	funcMap["basename"] = func(str string) string { return filepath.Base(str) }
	funcMap["PathEscape"] = func(str string) string { return url.PathEscape(str) }
	funcMap["humanizeBytes"] = func(size uint64) string { return humanize.Bytes(size) }
	funcMap["humanizeTime"] = func(t time.Time) string { return t.Format("2006-01-02 15:04:05") }

	tpl, err := template.New("object.gohtml").Funcs(funcMap).ParseFS(displaydata.TemplateRoot, "templates/object.gohtml")
	require.NoError(t, err)
	mt.Add("object.gohtml", tpl)
	r.HTMLRender = mt

	srv := &Server{
		templateFS: displaydata.TemplateRoot,
		metadata: &inventory.Metadata{
			ID:        "test-object-no-ext",
			Extension: nil,
			Files: map[string]*inventory.FileMetadata{
				"hash1": {
					InternalName: []string{"v1/content/file1.txt"},
					Extension: map[string]any{
						ext_NNNN_indexer.IndexerName: &indexer.ResultV2{
							Size:     500,
							Mimetype: "text/plain",
							Pronom:   "x-fmt/111",
						},
					},
				},
			},
		},
	}

	r.GET("/object/test-no-ext", srv.displayObject)

	req := httptest.NewRequest(http.MethodGet, "/object/test-no-ext", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	body := w.Body.String()
	require.Contains(t, body, "text/plain")
	require.Contains(t, body, "x-fmt/111")
	require.Contains(t, body, "500 B")
	// Since there is only the default area without subpaths, redundant "Area: Default Area" or "Total" should not clutter the UI
	require.NotContains(t, body, "Default Area")
	require.NotContains(t, body, "<h3>Total</h3>")
}

func TestReportTemplate_AreaStats(t *testing.T) {
	funcMap := sprig.FuncMap()
	funcMap["basename"] = func(str string) string { return filepath.Base(str) }
	funcMap["PathEscape"] = func(str string) string { return url.PathEscape(str) }
	funcMap["humanizeBytes"] = func(size uint64) string { return humanize.Bytes(size) }
	funcMap["humanizeTime"] = func(t time.Time) string { return t.Format("2006-01-02 15:04:05") }

	tpl, err := template.New("report.gohtml").Funcs(funcMap).ParseFS(displaydata.TemplateRoot, "templates/report.gohtml")
	require.NoError(t, err)

	areaStats := []*AreaReportStats{
		{
			Name:           "master",
			Path:           "data/master",
			Description:    "Master TIFFs",
			NumFiles:       10,
			DifferentFiles: 10,
			Size:           50000000,
			SizeStr:        "50 MB",
			AVLength:       "0:00:00",
			MimeTypes:      map[string]*MimeCount{"image/tiff": {SizeStr: "50 MB", Size: 50000000, Count: 10}},
			Pronoms:        map[string]*MimeCount{"fmt/353": {SizeStr: "50 MB", Size: 50000000, Count: 10}},
		},
		{
			Name:           "derivatives",
			Path:           "data/derivatives",
			Description:    "Web Derivatives",
			NumFiles:       10,
			DifferentFiles: 10,
			Size:           2000000,
			SizeStr:        "2.0 MB",
			AVLength:       "0:00:00",
			MimeTypes:      map[string]*MimeCount{"image/jpeg": {SizeStr: "2.0 MB", Size: 2000000, Count: 10}},
			Pronoms:        map[string]*MimeCount{"fmt/43": {SizeStr: "2.0 MB", Size: 2000000, Count: 10}},
		},
	}

	params := map[string]any{
		"objectpath":     "test/path",
		"gocfl":          "gocfl",
		"id":             "test-obj-report",
		"versions":       map[string]any{},
		"differentFiles": 20,
		"numFiles":       20,
		"size":           uint64(52000000),
		"noSizeFiles":    0,
		"mimeTypes": map[string]*MimeCount{
			"image/tiff": {SizeStr: "50 MB", Size: 50000000, Count: 10},
			"image/jpeg": {SizeStr: "2.0 MB", Size: 2000000, Count: 10},
		},
		"pronoms": map[string]*MimeCount{
			"fmt/353": {SizeStr: "50 MB", Size: 50000000, Count: 10},
			"fmt/43":  {SizeStr: "2.0 MB", Size: 2000000, Count: 10},
		},
		"areaStats":   areaStats,
		"reportAreas": []string{"master"},
		"files":       map[string]*inventory.FileMetadata{},
		"info":        map[string]any{},
		"avLength":    "0:00:00",
		"tree":        []*flatEdge{},
		"full":        false,
		"polyfilled":  false,
	}

	var buf bytes.Buffer
	err = tpl.Execute(&buf, params)
	require.NoError(t, err)

	htmlOut := buf.String()
	require.Contains(t, htmlOut, "Inhaltsübersicht / Content Overview")
	require.Contains(t, htmlOut, "Gesamt / Total")
	require.Contains(t, htmlOut, "Master TIFFs")
	require.Contains(t, htmlOut, "Web Derivatives")
	require.Contains(t, htmlOut, "50 MB")
	require.Contains(t, htmlOut, "2.0 MB")
	require.Contains(t, htmlOut, "Gelistete Bereiche / Listed Areas")
	require.Contains(t, htmlOut, "master")
}

func TestServer_ReportRoute_AreaStatsAndFiltering(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	mt := multitemplate.New()
	funcMap := sprig.FuncMap()
	funcMap["basename"] = func(str string) string { return filepath.Base(str) }
	funcMap["PathEscape"] = func(str string) string { return url.PathEscape(str) }
	funcMap["humanizeBytes"] = func(size uint64) string { return humanize.Bytes(size) }
	funcMap["humanizeTime"] = func(t time.Time) string { return t.Format("2006-01-02 15:04:05") }

	tpl, err := template.New("report.gohtml").Funcs(funcMap).ParseFS(displaydata.TemplateRoot, "templates/report.gohtml")
	require.NoError(t, err)
	mt.Add("report.gohtml", tpl)
	r.HTMLRender = mt

	srv := &Server{
		templateFS:  displaydata.TemplateRoot,
		reportAreas: []string{"master"},
		metadata: &inventory.Metadata{
			ID:   "test-report-obj",
			Head: inventory.NewVersionNumber().WithString("v1"),
			Extension: map[string]any{
				ext_NNNN_content_subpath.ContentSubPathName: map[string]ext_NNNN_content_subpath.ContentSubPathEntry{
					"master":      {Path: "data/master", Description: "Master Files"},
					"derivatives": {Path: "data/derivatives", Description: "Derivative Files"},
				},
			},
			Files: map[string]*inventory.FileMetadata{
				"hash1": {
					InternalName: []string{"v1/content/data/master/file1.tif"},
					VersionName: map[string][]string{
						"v1": {"data/master/file1.tif"},
					},
					Extension: map[string]any{
						ext_NNNN_content_subpath.ContentSubPathName: []string{"master"},
						ext_NNNN_indexer.IndexerName: &indexer.ResultV2{
							Size:     1000,
							Mimetype: "image/tiff",
							Pronom:   "fmt/353",
						},
					},
				},
				"hash2": {
					InternalName: []string{"v1/content/data/derivatives/file1.jpg"},
					VersionName: map[string][]string{
						"v1": {"data/derivatives/file1.jpg"},
					},
					Extension: map[string]any{
						ext_NNNN_content_subpath.ContentSubPathName: []string{"derivatives"},
						ext_NNNN_indexer.IndexerName: &indexer.ResultV2{
							Size:     200,
							Mimetype: "image/jpeg",
							Pronom:   "fmt/43",
						},
					},
				},
			},
		},
	}

	r.GET("/object/id/:id/report", srv.report)

	req := httptest.NewRequest(http.MethodGet, "/object/id/test-report-obj/report?full=true", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	body := w.Body.String()

	// Inhaltsübersicht has all areas
	require.Contains(t, body, "Master Files")
	require.Contains(t, body, "Derivative Files")

	// Notice for listed areas
	require.Contains(t, body, "Gelistete Bereiche / Listed Areas")
	require.Contains(t, body, "master")

	// Verzeichnisstruktur and Dateidetails only contain files matching reportAreas ("master")
	require.Contains(t, body, "data/master/file1.tif")
	require.NotContains(t, body, "data/derivatives/file1.jpg")
	require.NotContains(t, body, "file1.jpg")
	require.Contains(t, body, "image/tiff")
}

func TestServer_ReportRoute_EmptyReportAreas(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	mt := multitemplate.New()
	funcMap := sprig.FuncMap()
	funcMap["basename"] = func(str string) string { return filepath.Base(str) }
	funcMap["PathEscape"] = func(str string) string { return url.PathEscape(str) }
	funcMap["humanizeBytes"] = func(size uint64) string { return humanize.Bytes(size) }
	funcMap["humanizeTime"] = func(t time.Time) string { return t.Format("2006-01-02 15:04:05") }

	tpl, err := template.New("report.gohtml").Funcs(funcMap).ParseFS(displaydata.TemplateRoot, "templates/report.gohtml")
	require.NoError(t, err)
	mt.Add("report.gohtml", tpl)
	r.HTMLRender = mt

	srv := &Server{
		templateFS:  displaydata.TemplateRoot,
		reportAreas: []string{},
		metadata: &inventory.Metadata{
			ID:   "test-report-obj-all",
			Head: inventory.NewVersionNumber().WithString("v1"),
			Extension: map[string]any{
				ext_NNNN_content_subpath.ContentSubPathName: map[string]ext_NNNN_content_subpath.ContentSubPathEntry{
					"master":      {Path: "data/master", Description: "Master Files"},
					"derivatives": {Path: "data/derivatives", Description: "Derivative Files"},
				},
			},
			Files: map[string]*inventory.FileMetadata{
				"hash1": {
					InternalName: []string{"v1/content/data/master/file1.tif"},
					VersionName: map[string][]string{
						"v1": {"data/master/file1.tif"},
					},
					Extension: map[string]any{
						ext_NNNN_content_subpath.ContentSubPathName: []string{"master"},
						ext_NNNN_indexer.IndexerName: &indexer.ResultV2{
							Size:     1000,
							Mimetype: "image/tiff",
							Pronom:   "fmt/353",
						},
					},
				},
				"hash2": {
					InternalName: []string{"v1/content/data/derivatives/file1.jpg"},
					VersionName: map[string][]string{
						"v1": {"data/derivatives/file1.jpg"},
					},
					Extension: map[string]any{
						ext_NNNN_content_subpath.ContentSubPathName: []string{"derivatives"},
						ext_NNNN_indexer.IndexerName: &indexer.ResultV2{
							Size:     200,
							Mimetype: "image/jpeg",
							Pronom:   "fmt/43",
						},
					},
				},
			},
		},
	}

	r.GET("/object/id/:id/report", srv.report)

	req := httptest.NewRequest(http.MethodGet, "/object/id/test-report-obj-all/report?full=true", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	body := w.Body.String()

	// Notice says Alle / All
	require.Contains(t, body, "Gelistete Bereiche / Listed Areas: Alle / All")

	// Both files in tree and dateidetails
	require.Contains(t, body, "data/master/file1.tif")
	require.Contains(t, body, "data/derivatives/file1.jpg")
	require.Contains(t, body, "image/tiff")
	require.Contains(t, body, "image/jpeg")
}

func TestServer_MetadataAreaFilesAndStats_DisplayObject(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	mt := multitemplate.New()
	funcMap := sprig.FuncMap()
	funcMap["basename"] = func(str string) string { return filepath.Base(str) }
	funcMap["PathEscape"] = func(str string) string { return url.PathEscape(str) }
	funcMap["humanizeBytes"] = func(size uint64) string { return humanize.Bytes(size) }
	funcMap["humanizeTime"] = func(t time.Time) string { return t.Format("2006-01-02 15:04:05") }

	tpl, err := template.New("object.gohtml").Funcs(funcMap).ParseFS(displaydata.TemplateRoot, "templates/object.gohtml")
	require.NoError(t, err)
	mt.Add("object.gohtml", tpl)
	r.HTMLRender = mt

	srv := &Server{
		templateFS: displaydata.TemplateRoot,
		metadata: &inventory.Metadata{
			ID: "test-metadata-area-obj",
			Extension: map[string]any{
				ext_NNNN_content_subpath.ContentSubPathName: map[string]any{
					"content":  map[string]any{"path": "content", "description": "Content files"},
					"metadata": map[string]any{"path": "metadata", "description": "Metadata files"},
				},
			},
			Files: map[string]*inventory.FileMetadata{
				"hash-content": {
					InternalName: []string{"v1/content/document.pdf"},
					Extension: map[string]any{
						ext_NNNN_content_subpath.ContentSubPathName: []any{"content"},
						ext_NNNN_indexer.IndexerName: &indexer.ResultV2{
							Size:     5000,
							Mimetype: "application/pdf",
							Pronom:   "fmt/18",
						},
					},
				},
				"hash-thumb": {
					InternalName: []string{"v1/content/metadata/thumbnails/v1/00001.png"},
					Extension: map[string]any{
						ext_NNNN_content_subpath.ContentSubPathName: []any{"metadata"},
					},
				},
			},
		},
	}

	r.GET("/object/test-metadata", srv.displayObject)

	req := httptest.NewRequest(http.MethodGet, "/object/test-metadata", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	body := w.Body.String()

	require.Contains(t, body, "Content files")
	require.Contains(t, body, "Metadata files")
	require.Contains(t, body, "Without PRONOM")
	require.Contains(t, body, "Without MIME-Type")
	require.Contains(t, body, "Number of Files:")
}

func TestServer_MetadataAreaFilesAndStats_Report(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	mt := multitemplate.New()
	funcMap := sprig.FuncMap()
	funcMap["basename"] = func(str string) string { return filepath.Base(str) }
	funcMap["PathEscape"] = func(str string) string { return url.PathEscape(str) }
	funcMap["humanizeBytes"] = func(size uint64) string { return humanize.Bytes(size) }
	funcMap["humanizeTime"] = func(t time.Time) string { return t.Format("2006-01-02 15:04:05") }

	tpl, err := template.New("report.gohtml").Funcs(funcMap).ParseFS(displaydata.TemplateRoot, "templates/report.gohtml")
	require.NoError(t, err)
	mt.Add("report.gohtml", tpl)
	r.HTMLRender = mt

	srv := &Server{
		templateFS:  displaydata.TemplateRoot,
		reportAreas: []string{"content"},
		metadata: &inventory.Metadata{
			ID:   "test-metadata-report-obj",
			Head: inventory.NewVersionNumber().WithString("v1"),
			Extension: map[string]any{
				ext_NNNN_content_subpath.ContentSubPathName: map[string]any{
					"content":  map[string]any{"path": "content", "description": "Content files"},
					"metadata": map[string]any{"path": "metadata", "description": "Metadata files"},
				},
			},
			Files: map[string]*inventory.FileMetadata{
				"hash-content": {
					InternalName: []string{"v1/content/document.pdf"},
					VersionName: map[string][]string{
						"v1": {"document.pdf"},
					},
					Extension: map[string]any{
						ext_NNNN_content_subpath.ContentSubPathName: []any{"content"},
						ext_NNNN_indexer.IndexerName: &indexer.ResultV2{
							Size:     5000,
							Mimetype: "application/pdf",
							Pronom:   "fmt/18",
						},
					},
				},
				"hash-thumb": {
					InternalName: []string{"v1/content/metadata/thumbnails/v1/00001.png"},
					VersionName: map[string][]string{
						"v1": {"metadata/thumbnails/v1/00001.png"},
					},
					Extension: map[string]any{
						ext_NNNN_content_subpath.ContentSubPathName: []any{"metadata"},
					},
				},
			},
		},
	}

	r.GET("/object/id/:id/report", srv.report)

	req := httptest.NewRequest(http.MethodGet, "/object/id/test-metadata-report-obj/report?full=true", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	body := w.Body.String()

	// Inhaltsübersicht has both Content and Metadata areas
	require.Contains(t, body, "Content files")
	require.Contains(t, body, "Metadata files")
	require.Contains(t, body, "Ohne MIME-Type / Without MIME-Type")
	require.Contains(t, body, "Ohne PRONOM / Without PRONOM")
	require.Contains(t, body, "1 von 2 Dateien gezählt")

	// Notice says reportAreas is content
	require.Contains(t, body, "Gelistete Bereiche / Listed Areas")
	require.Contains(t, body, "content")

	// Filtered files contain only content file
	require.Contains(t, body, "document.pdf")
	require.NotContains(t, body, "metadata/thumbnails/v1/00001.png")
}

func TestStorageRootTemplate_Rendering(t *testing.T) {
	funcMap := sprig.FuncMap()
	funcMap["basename"] = func(str string) string { return filepath.Base(str) }
	funcMap["PathEscape"] = func(str string) string { return url.PathEscape(str) }
	funcMap["humanizeBytes"] = func(size uint64) string { return humanize.Bytes(size) }
	funcMap["humanizeTime"] = func(t time.Time) string { return t.Format("2006-01-02 15:04:05") }

	tpl, err := template.New("storageroot.gohtml").Funcs(funcMap).ParseFS(displaydata.TemplateRoot, "templates/storageroot.gohtml")
	require.NoError(t, err)

	params := map[string]any{
		"title":       "gocfl",
		"storageroot": "/data/ocfl_root",
		"folders":     []string{"folder1", "folder2/subfolder"},
	}

	var buf bytes.Buffer
	err = tpl.Execute(&buf, params)
	require.NoError(t, err)

	htmlOut := buf.String()
	require.Contains(t, htmlOut, "Storage Root")
	require.Contains(t, htmlOut, "/data/ocfl_root")
	require.Contains(t, htmlOut, "folder1")
	require.Contains(t, htmlOut, "folder2/subfolder")
	require.Contains(t, htmlOut, "folderSearch")
	require.Contains(t, htmlOut, `href="object/folder/folder1"`)
	require.Contains(t, htmlOut, `href="static/css/tailwind.min.css"`)
	require.Contains(t, htmlOut, `href="static/css/daisyui.min.css"`)
	require.Contains(t, htmlOut, `src="static/js/htmx-4.0.js"`)
	require.NotContains(t, htmlOut, `href="/static/`)
	require.NotContains(t, htmlOut, `href="/object/`)
}

func TestManifestTemplate_Rendering(t *testing.T) {
	funcMap := sprig.FuncMap()
	funcMap["basename"] = func(str string) string { return filepath.Base(str) }
	funcMap["PathEscape"] = func(str string) string { return url.PathEscape(str) }
	funcMap["humanizeBytes"] = func(size uint64) string { return humanize.Bytes(size) }
	funcMap["humanizeTime"] = func(t time.Time) string { return t.Format("2006-01-02 15:04:05") }

	tpl, err := template.New("manifest.gohtml").Funcs(funcMap).ParseFS(displaydata.TemplateRoot, "templates/manifest.gohtml")
	require.NoError(t, err)

	params := map[string]any{
		"title":    "Manifest",
		"id":       "test-obj-manifest",
		"versions": map[string]any{"v1": map[string]any{"Name": "v1"}},
		"files": map[string]any{
			"v1/content/doc.pdf": map[string]any{
				"Checksum":  "abc123sha512",
				"Pronom":    "fmt/18",
				"Mimetype":  "application/pdf",
				"IdxSize":   "2.5 MB",
				"Migration": map[string]string{},
			},
		},
	}

	var buf bytes.Buffer
	err = tpl.Execute(&buf, params)
	require.NoError(t, err)

	htmlOut := buf.String()
	require.Contains(t, htmlOut, "Manifest")
	require.Contains(t, htmlOut, "test-obj-manifest")
	require.Contains(t, htmlOut, "v1/content/doc.pdf")
	require.Contains(t, htmlOut, "fmt/18")
	require.Contains(t, htmlOut, "application/pdf")
	require.Contains(t, htmlOut, "2.5 MB")
	require.Contains(t, htmlOut, `href="../../../static/css/tailwind.min.css"`)
	require.Contains(t, htmlOut, `href="../../../static/css/daisyui.min.css"`)
	require.Contains(t, htmlOut, `href="../../../object/id/test-obj-manifest"`)
	require.Contains(t, htmlOut, `src="../../../static/js/htmx-4.0.js"`)
	require.NotContains(t, htmlOut, `href="/static/`)
	require.NotContains(t, htmlOut, `href="/object/`)
	require.NotContains(t, htmlOut, `src="/static/`)
}

func TestVersionTemplate_Rendering(t *testing.T) {
	funcMap := sprig.FuncMap()
	funcMap["basename"] = func(str string) string { return filepath.Base(str) }
	funcMap["PathEscape"] = func(str string) string { return url.PathEscape(str) }
	funcMap["humanizeBytes"] = func(size uint64) string { return humanize.Bytes(size) }
	funcMap["humanizeTime"] = func(t time.Time) string { return t.Format("2006-01-02 15:04:05") }

	tpl, err := template.New("version.gohtml").Funcs(funcMap).ParseFS(displaydata.TemplateRoot, "templates/version.gohtml")
	require.NoError(t, err)

	params := map[string]any{
		"title":    "Version",
		"id":       "test-obj-ver",
		"version":  "v1",
		"versions": map[string]any{"v1": map[string]any{"Name": "v1"}},
		"files": map[string]any{
			"doc.pdf": map[string]any{
				"Checksum":  "abc123sha512",
				"Size":      "2.5 MB",
				"CTime":     "2026-01-01T10:00:00Z",
				"OS":        "windows",
				"Attr":      "rw-r--r--",
				"Pronom":    "fmt/18",
				"Mimetype":  "application/pdf",
				"IdxSize":   "2.5 MB",
				"Migration": map[string]string{},
			},
		},
	}

	var buf bytes.Buffer
	err = tpl.Execute(&buf, params)
	require.NoError(t, err)

	htmlOut := buf.String()
	require.Contains(t, htmlOut, "v1")
	require.Contains(t, htmlOut, "test-obj-ver")
	require.Contains(t, htmlOut, "doc.pdf")
	require.Contains(t, htmlOut, "fmt/18")
	require.Contains(t, htmlOut, "application/pdf")
	require.Contains(t, htmlOut, "windows")
	require.Contains(t, htmlOut, `href="../../../../static/css/tailwind.min.css"`)
	require.Contains(t, htmlOut, `href="../../../../static/css/daisyui.min.css"`)
	require.Contains(t, htmlOut, `href="../../../../object/id/test-obj-ver/version/v1"`)
	require.Contains(t, htmlOut, `src="../../../../static/js/htmx-4.0.js"`)
	require.NotContains(t, htmlOut, `href="/static/`)
	require.NotContains(t, htmlOut, `href="/object/`)
	require.NotContains(t, htmlOut, `src="/static/`)
}

func TestDetailTemplate_Rendering(t *testing.T) {
	funcMap := sprig.FuncMap()
	funcMap["basename"] = func(str string) string { return filepath.Base(str) }
	funcMap["PathEscape"] = func(str string) string { return url.PathEscape(str) }
	funcMap["humanizeBytes"] = func(size uint64) string { return humanize.Bytes(size) }
	funcMap["humanizeTime"] = func(t time.Time) string { return t.Format("2006-01-02 15:04:05") }

	tpl, err := template.New("detail.gohtml").Funcs(funcMap).ParseFS(displaydata.TemplateRoot, "templates/detail.gohtml")
	require.NoError(t, err)

	status := map[string]any{
		"Checksum":        "deadbeef123456",
		"DigestAlgorithm": "sha512",
		"InternalNames":   []string{"v1/content/document.pdf"},
		"ExternalNames": map[string]any{
			"v1": []map[string]any{
				{
					"Name":  "document.pdf",
					"CTime": "2026-01-01 10:00:00",
					"MTime": "2026-01-01 10:00:00",
					"ATime": "2026-01-01 10:00:00",
					"Size":  "1.2 MB",
					"Attr":  "rw-r--r--",
					"OS":    "linux",
					"Sys":   `{"dev": 1}`,
				},
			},
		},
		"Fixity": map[string]string{
			"md5": "0123456789abcdef",
		},
		"Indexer": &indexer.ResultV2{
			Type:      "document",
			Subtype:   "pdf",
			Mimetypes: []string{"application/pdf"},
			Pronoms:   []string{"fmt/18"},
			Width:     1024,
			Height:    768,
		},
		"IndexerJSON": `{"sample": "data"}`,
	}

	params := map[string]any{
		"title":  "Detail",
		"id":     "test-detail-obj",
		"status": status,
	}

	var buf bytes.Buffer
	err = tpl.Execute(&buf, params)
	require.NoError(t, err)

	htmlOut := buf.String()
	require.Contains(t, htmlOut, "sha512")
	require.Contains(t, htmlOut, "deadbeef123456")
	require.Contains(t, htmlOut, "v1/content/document.pdf")
	require.Contains(t, htmlOut, "document.pdf")
	require.Contains(t, htmlOut, "0123456789abcdef")
	require.Contains(t, htmlOut, "fmt/18")
	require.Contains(t, htmlOut, "application/pdf")
	require.Contains(t, htmlOut, "1024")
	require.Contains(t, htmlOut, "Overview & Checksums")
	require.Contains(t, htmlOut, "Filesystem & Names")
	require.Contains(t, htmlOut, "Indexer & Metadata")
	require.Contains(t, htmlOut, `href="../../../../static/css/tailwind.min.css"`)
	require.Contains(t, htmlOut, `href="../../../../static/css/daisyui.min.css"`)
	require.Contains(t, htmlOut, `src="../../../../static/js/htmx-4.0.js"`)
	require.Contains(t, htmlOut, `src="../../../../static/js/json-viewer.bundle.js"`)
	require.NotContains(t, htmlOut, `href="/static/`)
	require.NotContains(t, htmlOut, `src="/static/`)
}

func TestFmtDuration(t *testing.T) {
	tests := []struct {
		name     string
		seconds  uint
		expected string
	}{
		{
			name:     "zero seconds",
			seconds:  0,
			expected: "0:00:00",
		},
		{
			name:     "29 seconds rounds down",
			seconds:  29,
			expected: "0:00:00",
		},
		{
			name:     "30 seconds rounds up to 1 minute",
			seconds:  30,
			expected: "0:01:00",
		},
		{
			name:     "89 seconds rounds down to 1 minute",
			seconds:  89,
			expected: "0:01:00",
		},
		{
			name:     "90 seconds rounds up to 2 minutes",
			seconds:  90,
			expected: "0:02:00",
		},
		{
			name:     "3599 seconds rounds to 1 hour",
			seconds:  3599,
			expected: "1:00:00",
		},
		{
			name:     "1 hour 1 minute",
			seconds:  3660,
			expected: "1:01:00",
		},
		{
			name:     "25 hours 30 minutes",
			seconds:  25*3600 + 30*60,
			expected: "25:30:00",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := fmtDuration(tt.seconds)
			require.Equal(t, tt.expected, result)
		})
	}
}
