package forge

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/k0styanpro/depscout/internal/model"
)

const GitHubDefaultBaseURL = "https://api.github.com"

type Repo struct {
	Owner       string
	Name        string
	ProjectPath string
}

type GitHubClient struct {
	BaseURL    string
	HTTPClient *http.Client
	Token      string
}

type repositoryResponse struct {
	Archived      bool   `json:"archived"`
	PushedAt      string `json:"pushed_at"`
	DefaultBranch string `json:"default_branch"`
}

type releaseResponse struct {
	PublishedAt string `json:"published_at"`
}

func ParseGitHubModule(modulePath string) (Repo, bool) {
	parts := strings.Split(modulePath, "/")
	if len(parts) < 3 || parts[0] != "github.com" || parts[1] == "" || parts[2] == "" {
		return Repo{}, false
	}
	return Repo{Owner: parts[1], Name: parts[2]}, true
}

func (c GitHubClient) Fetch(ctx context.Context, module model.Module) (*model.ForgeSignal, error) {
	repo, ok := ParseGitHubModule(module.Path)
	if !ok {
		return nil, nil
	}

	baseURL := c.BaseURL
	if baseURL == "" {
		baseURL = GitHubDefaultBaseURL
	}
	httpClient := c.HTTPClient
	if httpClient == nil {
		httpClient = http.DefaultClient
	}

	repoResp, status, err := c.getRepository(ctx, httpClient, strings.TrimRight(baseURL, "/"), repo)
	if err != nil {
		return &model.ForgeSignal{Host: "github.com", Owner: repo.Owner, Repo: repo.Name, Unavailable: err.Error()}, nil
	}
	if status == http.StatusForbidden || status == http.StatusTooManyRequests {
		return &model.ForgeSignal{Host: "github.com", Owner: repo.Owner, Repo: repo.Name, Unavailable: fmt.Sprintf("github status %d", status)}, nil
	}
	if status < 200 || status > 299 {
		return &model.ForgeSignal{Host: "github.com", Owner: repo.Owner, Repo: repo.Name, Unavailable: fmt.Sprintf("github status %d", status)}, nil
	}

	var pushedAt *time.Time
	if repoResp.PushedAt != "" {
		if parsed, err := time.Parse(time.RFC3339, repoResp.PushedAt); err == nil {
			pushedAt = &parsed
		}
	}

	latestRelease := c.fetchLatestRelease(ctx, httpClient, strings.TrimRight(baseURL, "/"), repo)
	return &model.ForgeSignal{
		Host:          "github.com",
		Owner:         repo.Owner,
		Repo:          repo.Name,
		Archived:      repoResp.Archived,
		PushedAt:      pushedAt,
		LatestRelease: latestRelease,
		DefaultBranch: repoResp.DefaultBranch,
	}, nil
}

func (c GitHubClient) getRepository(ctx context.Context, httpClient *http.Client, baseURL string, repo Repo) (repositoryResponse, int, error) {
	var decoded repositoryResponse
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fmt.Sprintf("%s/repos/%s/%s", baseURL, repo.Owner, repo.Name), nil)
	if err != nil {
		return decoded, 0, err
	}
	c.authorize(req)
	resp, err := httpClient.Do(req)
	if err != nil {
		return decoded, 0, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return decoded, resp.StatusCode, nil
	}
	if err := json.NewDecoder(resp.Body).Decode(&decoded); err != nil {
		return decoded, resp.StatusCode, err
	}
	return decoded, resp.StatusCode, nil
}

func (c GitHubClient) fetchLatestRelease(ctx context.Context, httpClient *http.Client, baseURL string, repo Repo) *time.Time {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fmt.Sprintf("%s/repos/%s/%s/releases/latest", baseURL, repo.Owner, repo.Name), nil)
	if err != nil {
		return nil
	}
	c.authorize(req)
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return nil
	}
	var decoded releaseResponse
	if err := json.NewDecoder(resp.Body).Decode(&decoded); err != nil {
		return nil
	}
	if decoded.PublishedAt == "" {
		return nil
	}
	parsed, err := time.Parse(time.RFC3339, decoded.PublishedAt)
	if err != nil {
		return nil
	}
	return &parsed
}

func (c GitHubClient) authorize(req *http.Request) {
	if c.Token != "" {
		req.Header.Set("Authorization", "Bearer "+c.Token)
	}
	req.Header.Set("Accept", "application/vnd.github+json")
}
