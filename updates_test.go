package main

import (
	"encoding/json"
	"os"
	"testing"
)

// Personal builds use manual downloads. Merging upstream must not restore
// its updater configuration and replace the personal app with upstream.
func TestUpdatesConfig(t *testing.T) {
	data, err := os.ReadFile("mygo.json")
	if err != nil {
		t.Fatal(err)
	}
	var cfg struct {
		Updates json.RawMessage `json:"updates"`
	}
	if err := json.Unmarshal(data, &cfg); err != nil {
		t.Fatal(err)
	}
	if cfg.Updates != nil {
		t.Errorf("personal builds must omit updates configuration: %s", cfg.Updates)
	}
}
