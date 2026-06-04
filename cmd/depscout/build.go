package main

import (
	"runtime/debug"
)

type buildMetadata struct {
	version string
	commit  string
	date    string
}

func currentBuildMetadata() buildMetadata {
	metadata := buildMetadata{
		version: version,
		commit:  commit,
		date:    date,
	}
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return metadata
	}
	return resolveBuildMetadata(metadata, info)
}

func resolveBuildMetadata(metadata buildMetadata, info *debug.BuildInfo) buildMetadata {
	if metadata.version == "dev" && info != nil && info.Main.Version != "" && info.Main.Version != "(devel)" {
		metadata.version = info.Main.Version
	}

	settings := buildSettings(info)
	if metadata.commit == "none" {
		if revision := settings["vcs.revision"]; revision != "" {
			metadata.commit = shortCommit(revision)
		}
	}
	if metadata.date == "unknown" {
		if buildTime := settings["vcs.time"]; buildTime != "" {
			metadata.date = buildTime
		}
	}
	return metadata
}

func buildSettings(info *debug.BuildInfo) map[string]string {
	settings := map[string]string{}
	if info == nil {
		return settings
	}
	for _, setting := range info.Settings {
		settings[setting.Key] = setting.Value
	}
	return settings
}

func shortCommit(revision string) string {
	if len(revision) <= 12 {
		return revision
	}
	return revision[:12]
}
