package osv

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/k0styanpro/depscout/internal/model"
)

func TestQueryBatchSendsGoEcosystemAndMapsResults(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/querybatch" {
			t.Fatalf("path = %q, want /v1/querybatch", r.URL.Path)
		}
		var req batchRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatalf("Decode request error = %v", err)
		}
		if req.Queries[0].Package.Ecosystem != "Go" {
			t.Fatalf("ecosystem = %q, want Go", req.Queries[0].Package.Ecosystem)
		}
		if req.Queries[0].Package.Name != "github.com/old/lib" || req.Queries[0].Version != "v1.2.3" {
			t.Fatalf("unexpected query: %#v", req.Queries[0])
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"results":[{"vulns":[{"id":"GHSA-1111","modified":"2026-01-02T03:04:05Z"}]}]}`))
	}))
	defer server.Close()

	client := Client{BaseURL: server.URL, HTTPClient: server.Client()}
	got, err := client.QueryBatch(context.Background(), []model.Module{{Path: "github.com/old/lib", Version: "v1.2.3"}})
	if err != nil {
		t.Fatalf("QueryBatch() error = %v", err)
	}
	if len(got["github.com/old/lib"]) != 1 || got["github.com/old/lib"][0].ID != "GHSA-1111" {
		t.Fatalf("vulns = %#v", got)
	}
}
