package main

import "testing"

func TestCustomVersion(t *testing.T) {
	for _, tc := range []struct{ upstream, want string }{
		{"v0.6.0", "0.6.1"},
		{"v0.6.1-preview.7", "0.6.2"},
		{"v0.6.1-preview.8", "0.6.2"},
		{"v0.6.1", "0.6.2"},
		{"v0.7.0-preview.1", "0.7.1"},
		{"v1.0.0", "1.0.1"},
		{"0.6.9", "0.6.10"},
	} {
		t.Run(tc.upstream, func(t *testing.T) {
			got, err := CustomVersion(tc.upstream)
			if err != nil || got.String() != tc.want {
				t.Fatalf("CustomVersion = %s, %v; want %s", got, err, tc.want)
			}
		})
	}
	for _, upstream := range []string{"", "bad", "v0.6.1-custom.1", "v0.6.1-preview.0", "v0.6.1-preview.01", "v0.6.1-preview.-1", "v0.6.1-preview.1.extra"} {
		if _, err := CustomVersion(upstream); err == nil {
			t.Errorf("accepted invalid upstream release %q", upstream)
		}
	}
}
