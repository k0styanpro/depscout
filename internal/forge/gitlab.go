package forge

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/k0styanpro/depscout/internal/model"
)

const GitLabDefaultBaseURL = "https://gitlab.com/api/v4"

type GitLabClient struct {
	BaseURL    string
	HTTPClient *http.Client
	Token      string
}

type gitLabProjectResponse struct {
	Archived      bool   `json:"archived"`
	LastActivity  string `json:"last_activity_at"`
	DefaultBranch string `json:"default_branch"`
	PathNamespace string `json:"path_with_namespace"`
}

type gitLabReleaseResponse struct {
	ReleasedAt string `json:"released_at"`
}

func ParseGitLabModule(modulePath string) (Repo, bool) {
	candidates := gitLabProjectCandidates(modulePath)
	if len(candidates) == 0 {
		return Repo{}, false
	}
	return repoFromGitLabProject(candidates[0]), true
}

func (c GitLabClient) Fetch(ctx context.Context, module model.Module) (*model.ForgeSignal, error) {
	candidates := gitLabProjectCandidates(module.Path)
	if len(candidates) == 0 {
		return nil, nil
	}

	baseURL := c.BaseURL
	if baseURL == "" {
		baseURL = GitLabDefaultBaseURL
	}
	httpClient := c.HTTPClient
	if httpClient == nil {
		httpClient = http.DefaultClient
	}

	var lastStatus int
	for _, projectPath := range candidates {
		projectResp, status, err := c.getProject(ctx, httpClient, strings.TrimRight(baseURL, "/"), projectPath)
		if err != nil {
			repo := repoFromGitLabProject(projectPath)
			return &model.ForgeSignal{Host: "gitlab.com", Owner: repo.Owner, Repo: repo.Name, Unavailable: err.Error()}, nil
		}
		lastStatus = status
		if status == http.StatusNotFound {
			continue
		}
		repo := repoFromGitLabProject(projectPath)
		if projectResp.PathNamespace != "" {
			repo = repoFromGitLabProject(projectResp.PathNamespace)
		}
		if status == http.StatusForbidden || status == http.StatusTooManyRequests {
			return &model.ForgeSignal{Host: "gitlab.com", Owner: repo.Owner, Repo: repo.Name, Unavailable: fmt.Sprintf("gitlab status %d", status)}, nil
		}
		if status < 200 || status > 299 {
			return &model.ForgeSignal{Host: "gitlab.com", Owner: repo.Owner, Repo: repo.Name, Unavailable: fmt.Sprintf("gitlab status %d", status)}, nil
		}

		var pushedAt *time.Time
		if projectResp.LastActivity != "" {
			if parsed, err := time.Parse(time.RFC3339, projectResp.LastActivity); err == nil {
				pushedAt = &parsed
			}
		}
		latestRelease := c.fetchLatestRelease(ctx, httpClient, strings.TrimRight(baseURL, "/"), projectPath)
		return &model.ForgeSignal{
			Host:          "gitlab.com",
			Owner:         repo.Owner,
			Repo:          repo.Name,
			Archived:      projectResp.Archived,
			PushedAt:      pushedAt,
			LatestRelease: latestRelease,
			DefaultBranch: projectResp.DefaultBranch,
		}, nil
	}

	repo := repoFromGitLabProject(candidates[len(candidates)-1])
	return &model.ForgeSignal{Host: "gitlab.com", Owner: repo.Owner, Repo: repo.Name, Unavailable: fmt.Sprintf("gitlab status %d", lastStatus)}, nil
}

func (c GitLabClient) getProject(ctx context.Context, httpClient *http.Client, baseURL string, projectPath string) (gitLabProjectResponse, int, error) {
	var decoded gitLabProjectResponse
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fmt.Sprintf("%s/projects/%s", baseURL, url.PathEscape(projectPath)), nil)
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

func (c GitLabClient) fetchLatestRelease(ctx context.Context, httpClient *http.Client, baseURL string, projectPath string) *time.Time {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fmt.Sprintf("%s/projects/%s/releases?per_page=1", baseURL, url.PathEscape(projectPath)), nil)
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
	var decoded []gitLabReleaseResponse
	if err := json.NewDecoder(resp.Body).Decode(&decoded); err != nil {
		return nil
	}
	if len(decoded) == 0 || decoded[0].ReleasedAt == "" {
		return nil
	}
	parsed, err := time.Parse(time.RFC3339, decoded[0].ReleasedAt)
	if err != nil {
		return nil
	}
	return &parsed
}

func (c GitLabClient) authorize(req *http.Request) {
	if c.Token != "" {
		req.Header.Set("PRIVATE-TOKEN", c.Token)
	}
	req.Header.Set("Accept", "application/json")
}

func gitLabProjectCandidates(modulePath string) []string {
	parts := strings.Split(modulePath, "/")
	if len(parts) < 3 || parts[0] != "gitlab.com" || parts[1] == "" || parts[2] == "" {
		return nil
	}
	segments := parts[1:]
	candidates := make([]string, 0, len(segments)-1)
	for end := len(segments); end >= 2; end-- {
		candidates = append(candidates, strings.Join(segments[:end], "/"))
	}
	return candidates
}

func repoFromGitLabProject(projectPath string) Repo {
	segments := strings.Split(projectPath, "/")
	if len(segments) == 0 {
		return Repo{}
	}
	if len(segments) == 1 {
		return Repo{Name: segments[0], ProjectPath: projectPath}
	}
	return Repo{
		Owner:       strings.Join(segments[:len(segments)-1], "/"),
		Name:        segments[len(segments)-1],
		ProjectPath: projectPath,
	}
}
