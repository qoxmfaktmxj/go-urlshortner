package service

import "testing"

func TestNormalizeURL(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		input   string
		want    string
		wantErr bool
	}{
		{name: "valid https", input: "https://example.com/path?q=1", want: "https://example.com/path?q=1"},
		{name: "valid http with uppercase host", input: "http://EXAMPLE.COM/demo", want: "http://example.com/demo"},
		{name: "missing scheme", input: "example.com/demo", wantErr: true},
		{name: "unsupported scheme", input: "javascript:alert(1)", wantErr: true},
		{name: "blank", input: "   ", wantErr: true},
	}

	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, err := NormalizeURL(tc.input)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("NormalizeURL(%q) expected error", tc.input)
				}
				return
			}

			if err != nil {
				t.Fatalf("NormalizeURL(%q) error = %v", tc.input, err)
			}
			if got != tc.want {
				t.Fatalf("NormalizeURL(%q) = %q, want %q", tc.input, got, tc.want)
			}
		})
	}
}
