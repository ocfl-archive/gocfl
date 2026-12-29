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

package displaydata

import (
	"embed"
)

//go:embed css/tailwind.min.css
//go:embed css/daisyui.min.css
//go:embed css/daisyui-themes.min.css
//go:embed css/interface.css
//go:embed js/htmx-4.0.js
//go:embed js/theme-init.js
//go:embed js/theme.js
//go:embed js/json-viewer.bundle.js
//go:embed js/paged.js
//go:embed js/paged.polyfill.js
var WebRoot embed.FS

//go:embed templates/object.gohtml
//go:embed templates/storageroot.gohtml
//go:embed templates/manifest.gohtml
//go:embed templates/external.gohtml
//go:embed templates/version.gohtml
//go:embed templates/detail.gohtml
//go:embed templates/report.gohtml
var TemplateRoot embed.FS
