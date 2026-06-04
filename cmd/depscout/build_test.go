package main

import (
	"runtime/debug"
	"testing"
)

func TestResolveBuildMetadataUsesModuleVersionFallback(t *testing.T) {
	info := &debug.BuildInfo{
		Main: debug.Module{Version: "v0.1.0"},
		Settings: []debug.BuildSetting{
			{Key: "vcs.revision", Value: "abcdef1234567890"},
			{Key: "vcs.time", Value: "2026-06-04T09:15:00Z"},
		},
	}

	got := resolveBuildMetadata(buildMetadata{
		version: "dev",
		commit:  "none",
		date:    "unknown",
	}, info)

	if got.version != "v0.1.0" {
		t.Fatalf("version = %q, want v0.1.0", got.version)
	}
	if got.commit != "abcdef123456" {
		t.Fatalf("commit = %q, want abcdef123456", got.commit)
	}
	if got.date != "2026-06-04T09:15:00Z" {
		t.Fatalf("date = %q, want build time", got.date)
	}
}

func TestResolveBuildMetadataKeepsLdflags(t *testing.T) {
	info := &debug.BuildInfo{
		Main: debug.Module{Version: "v0.1.0"},
		Settings: []debug.BuildSetting{
			{Key: "vcs.revision", Value: "abcdef1234567890"},
			{Key: "vcs.time", Value: "2026-06-04T09:15:00Z"},
		},
	}

	got := resolveBuildMetadata(buildMetadata{
		version: "1.2.3",
		commit:  "release",
		date:    "2026-01-01",
	}, info)

	if got.version != "1.2.3" || got.commit != "release" || got.date != "2026-01-01" {
		t.Fatalf("metadata = %#v, want ldflags values", got)
	}
}
