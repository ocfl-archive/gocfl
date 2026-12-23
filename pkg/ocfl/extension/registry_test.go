package extension

import "testing"

func TestIsRegisteredExtensionName(t *testing.T) {
	tests := []struct {
		name   string
		params map[string]string
		want   bool
	}{
		{name: "0005-mutable-head", want: true},
		{name: "unregistered", want: false},
		{name: "local-extension", params: map[string]string{ParamRegisteredExtensions: "local-extension, another-extension"}, want: true},
		{name: "another-extension", params: map[string]string{ParamRegisteredExtensions: "local-extension, another-extension"}, want: true},
		{name: "0005-mutable-head", params: map[string]string{ParamRegisteredExtensions: "local-extension"}, want: false},
		{name: "local-extension", params: map[string]string{ParamRegisteredExtensions: " local-extension , another-extension "}, want: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := IsRegisteredExtensionName(test.name, test.params); got != test.want {
				t.Fatalf("IsRegisteredExtensionName(%q) = %t, want %t", test.name, got, test.want)
			}
		})
	}
}
