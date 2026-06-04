package osv

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/k0styanpro/depscout/internal/model"
)

const DefaultBaseURL = "https://api.osv.dev"

type Client struct {
	BaseURL    string
	HTTPClient *http.Client
}

type batchRequest struct {
	Queries []query `json:"queries"`
}

type query struct {
	Package packageSpec `json:"package"`
	Version string      `json:"version,omitempty"`
}

type packageSpec struct {
	Name      string `json:"name"`
	Ecosystem string `json:"ecosystem"`
}

type batchResponse struct {
	Results []queryResult `json:"results"`
}

type queryResult struct {
	Vulns []vuln `json:"vulns"`
}

type vuln struct {
	ID       string `json:"id"`
	Modified string `json:"modified"`
}

func (c Client) QueryBatch(ctx context.Context, modules []model.Module) (map[string][]model.Vulnerability, error) {
	baseURL := c.BaseURL
	if baseURL == "" {
		baseURL = DefaultBaseURL
	}
	httpClient := c.HTTPClient
	if httpClient == nil {
		httpClient = http.DefaultClient
	}

	request := batchRequest{Queries: make([]query, 0, len(modules))}
	paths := make([]string, 0, len(modules))
	for _, module := range modules {
		if module.Main || module.Version == "" {
			continue
		}
		request.Queries = append(request.Queries, query{
			Package: packageSpec{Name: module.Path, Ecosystem: "Go"},
			Version: module.Version,
		})
		paths = append(paths, module.Path)
	}
	if len(request.Queries) == 0 {
		return map[string][]model.Vulnerability{}, nil
	}

	body, err := json.Marshal(request)
	if err != nil {
		return nil, fmt.Errorf("encode osv request: %w", err)
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(baseURL, "/")+"/v1/querybatch", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("create osv request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("query osv: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return nil, fmt.Errorf("query osv: status %d", resp.StatusCode)
	}

	var decoded batchResponse
	if err := json.NewDecoder(resp.Body).Decode(&decoded); err != nil {
		return nil, fmt.Errorf("decode osv response: %w", err)
	}
	if len(decoded.Results) != len(paths) {
		return nil, fmt.Errorf("decode osv response: got %d results for %d queries", len(decoded.Results), len(paths))
	}

	result := map[string][]model.Vulnerability{}
	for i, queryResult := range decoded.Results {
		for _, found := range queryResult.Vulns {
			result[paths[i]] = append(result[paths[i]], model.Vulnerability{ID: found.ID, Modified: found.Modified})
		}
	}
	return result, nil
}
