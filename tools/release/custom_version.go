package main

import "fmt"

// CustomVersion keeps a personal release above both upstream's stable
// release and the previous personal release, without reusing a version.
func CustomVersion(upstream, previous string) (Version, error) {
	v, err := ParseVersion(upstream)
	if err != nil {
		return Version{}, fmt.Errorf("upstream: %w", err)
	}
	if previous != "" {
		last, err := ParseVersion(previous)
		if err != nil {
			return Version{}, fmt.Errorf("previous personal release: %w", err)
		}
		if last.Compare(v) > 0 {
			v = last
		}
	}
	return v.Next(Patch), nil
}
