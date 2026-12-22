package main

import (
	"fmt"
	"strconv"
	"strings"
)

// CustomVersion is one patch above upstream's release line, including
// previews. Personal revisions change their suffix, never this base.
func CustomVersion(upstream string) (Version, error) {
	base := strings.TrimPrefix(upstream, "v")
	if before, revision, ok := strings.Cut(base, "-preview."); ok {
		n, err := strconv.Atoi(revision)
		if err != nil || n < 1 || strconv.Itoa(n) != revision {
			return Version{}, fmt.Errorf("invalid upstream preview: %q", upstream)
		}
		base = before
	}
	v, err := ParseVersion(base)
	if err != nil {
		return Version{}, fmt.Errorf("upstream: %w", err)
	}
	return v.Next(Patch), nil
}
