package forge

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/k0styanpro/depscout/internal/model"
)

func TestParseGitHubModule(t *testing.T) {
	repo, ok := ParseGitHubModule("github.com/go-chi/chi/v5")
	if !ok {
		t.Fatal("ParseGitHubModule() ok = false, want true")
	}
	if repo.Owner != "go-chi" || repo.Name != "chi" {
		t.Fatalf("repo = %#v, want go-chi/chi", repo)
	}
}

func TestFetchGitHubMetadata(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/repos/acme/lib":
			_, _ = w.Write([]byte(`{"archived":true,"pushed_at":"2025-01-02T03:04:05Z","default_branch":"main"}`))
		case "/repos/acme/lib/releases/latest":
			_, _ = w.Write([]byte(`{"published_at":"2024-01-02T03:04:05Z"}`))
		default:
			t.Fatalf("unexpected path %s", r.URL.Path)
		}
	}))
	defer server.Close()

	client := GitHubClient{BaseURL: server.URL, HTTPClient: server.Client()}
	got, err := client.Fetch(context.Background(), model.Module{Path: "github.com/acme/lib"})
	if err != nil {
		t.Fatalf("Fetch() error = %v", err)
	}
	if !got.Archived || got.Owner != "acme" || got.Repo != "lib" {
		t.Fatalf("metadata = %#v", got)
	}
	if got.LatestRelease == nil {
		t.Fatalf("LatestRelease = nil, want timestamp")
	}
}
