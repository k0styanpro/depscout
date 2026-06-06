package forge

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/k0styanpro/depscout/internal/model"
)

func TestParseGitLabModule(t *testing.T) {
	repo, ok := ParseGitLabModule("gitlab.com/acme/platform/pkg")
	if !ok {
		t.Fatal("ParseGitLabModule() ok = false, want true")
	}
	if repo.Owner != "acme/platform" || repo.Name != "pkg" {
		t.Fatalf("repo = %#v, want acme/platform/pkg", repo)
	}
}

func TestFetchGitLabMetadata(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.EscapedPath() {
		case "/projects/acme%2Flib%2Fpkg":
			http.NotFound(w, r)
		case "/projects/acme%2Flib":
			_, _ = w.Write([]byte(`{"archived":true,"last_activity_at":"2025-01-02T03:04:05Z","default_branch":"main","path_with_namespace":"acme/lib"}`))
		case "/projects/acme%2Flib/releases":
			_, _ = w.Write([]byte(`[{"released_at":"2024-01-02T03:04:05Z"}]`))
		default:
			t.Fatalf("unexpected path %s", r.URL.String())
		}
	}))
	defer server.Close()

	client := GitLabClient{BaseURL: server.URL, HTTPClient: server.Client()}
	got, err := client.Fetch(context.Background(), model.Module{Path: "gitlab.com/acme/lib/pkg"})
	if err != nil {
		t.Fatalf("Fetch() error = %v", err)
	}
	if !got.Archived || got.Host != "gitlab.com" || got.Owner != "acme" || got.Repo != "lib" {
		t.Fatalf("metadata = %#v", got)
	}
	if got.LatestRelease == nil {
		t.Fatalf("LatestRelease = nil, want timestamp")
	}
}
