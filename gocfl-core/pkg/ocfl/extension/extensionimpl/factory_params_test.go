package extensionimpl

import (
	"testing"

	"github.com/ocfl-archive/gocfl/gocfl-core/pkg/ocfl/extension"
	"github.com/ocfl-archive/gocfl/gocfl-core/pkg/ocfl/object"
)

func TestEffectiveExtensionParamsDoesNotForwardRegistryConfiguration(t *testing.T) {
	factory := &Factory[object.ExtensionManager]{
		extensionParams: map[string]string{
			extension.ParamRegisteredExtensions: "local-extension",
			"custom-extension-option":           "value",
		},
	}

	params := factory.effectiveExtensionParams()
	if _, ok := params[extension.ParamRegisteredExtensions]; ok {
		t.Fatal("registry configuration must not be forwarded as an extension parameter")
	}
	if got := params["custom-extension-option"]; got != "value" {
		t.Fatalf("custom extension parameter = %q, want %q", got, "value")
	}
}
