package main

import "testing"

func TestCustomVersion(t *testing.T) {
	for _, tc := range []struct{ upstream, previous, want string }{
		{"v0.6.0", "", "0.6.1"},
		{"v0.6.0", "v0.6.1", "0.6.2"},
		{"v0.6.0", "v0.6.2", "0.6.3"},
		{"v0.7.0", "v0.6.3", "0.7.1"},
		{"v0.6.1", "v0.6.1", "0.6.2"},
		{"v1.0.0", "v0.9.9", "1.0.1"},
		{"v0.6.9", "v0.6.10", "0.6.11"},
	} {
		t.Run(tc.upstream+"/"+tc.previous, func(t *testing.T) {
			got, err := CustomVersion(tc.upstream, tc.previous)
			if err != nil || got.String() != tc.want {
				t.Fatalf("CustomVersion = %s, %v; want %s", got, err, tc.want)
			}
		})
	}
	for _, tc := range [][2]string{
		{"", "v0.6.1"}, {"v0.6.1-preview.1", "v0.6.1"},
		{"v0.6.0", "v0.6.1-preview.1"}, {"v0.6.0", "bad"},
	} {
		if _, err := CustomVersion(tc[0], tc[1]); err == nil {
			t.Errorf("accepted invalid releases %q", tc)
		}
	}
}
