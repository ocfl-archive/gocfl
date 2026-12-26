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
//go:embed templates/version.gohtml
//go:embed templates/detail.gohtml
//go:embed templates/report.gohtml
var TemplateRoot embed.FS
