// Package cloud implements the small part of the GitHub REST API Cure needs
// for cloud backup. It deliberately has no dependency on the catalog client:
// catalog calls are anonymous and cached, while backups are authenticated and
// must never be served from cache.
package cloud

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	// DefaultBaseURL is the public GitHub API.
	DefaultBaseURL = "https://api.github.com"
	// maxResponseBytes caps API responses so a broken or hostile endpoint
	// cannot exhaust memory. GitHub's file API supports files up to 100 MB;
	// Cure's own backup is capped well below this.
	maxResponseBytes = 16 << 20
)

// ErrNotFound reports a missing repository, file, or blob.
var ErrNotFound = errors.New("GitHub resource not found")

// ErrUnauthorized reports an expired or rejected token.
var ErrUnauthorized = errors.New("GitHub sign-in is no longer valid")

// ErrForbidden reports a token without enough permission for the request.
var ErrForbidden = errors.New("GitHub token does not have permission for this request")

// Client talks to the GitHub REST API with a user token.
type Client struct {
	Token   string
	BaseURL string
	HTTP    *http.Client
}

// NewClient returns a client that authenticates with token.
func NewClient(token string) *Client {
	return &Client{
		Token:   token,
		BaseURL: DefaultBaseURL,
		HTTP:    &http.Client{Timeout: 45 * time.Second},
	}
}

// User is the authenticated GitHub account.
type User struct {
	Login string `json:"login"`
	Name  string `json:"name"`
}

// Repo describes a repository used for backups.
type Repo struct {
	FullName      string `json:"full_name"`
	DefaultBranch string `json:"default_branch"`
	Private       bool   `json:"private"`
	HTMLURL       string `json:"html_url"`
}

// FileCommit describes one commit that changed a repository file.
type FileCommit struct {
	SHA     string
	Message string
	Author  string
	Date    string
	URL     string
}

// ListFileCommits returns commits touching path, newest first.
func (c *Client) ListFileCommits(ctx context.Context, fullName, path string, limit int) ([]FileCommit, error) {
	owner, repo, err := SplitRepo(fullName)
	if err != nil {
		return nil, err
	}
	if limit <= 0 || limit > 100 {
		limit = 30
	}
	query := url.Values{
		"path":     {path},
		"per_page": {fmt.Sprintf("%d", limit)},
	}
	endpoint := "/repos/" + escape(owner) + "/" + escape(repo) + "/commits?" + query.Encode()

	var raw []struct {
		SHA    string `json:"sha"`
		Commit struct {
			Message string `json:"message"`
			Author  struct {
				Name string `json:"name"`
				Date string `json:"date"`
			} `json:"author"`
			Committer struct {
				Date string `json:"date"`
			} `json:"committer"`
		} `json:"commit"`
		HTMLURL string `json:"html_url"`
	}
	if err := c.do(ctx, http.MethodGet, endpoint, nil, &raw); err != nil {
		return nil, err
	}
	commits := make([]FileCommit, 0, len(raw))
	for _, item := range raw {
		date := item.Commit.Author.Date
		if date == "" {
			date = item.Commit.Committer.Date
		}
		message := item.Commit.Message
		if line, _, ok := strings.Cut(message, "\n"); ok {
			message = line
		}
		commits = append(commits, FileCommit{
			SHA:     item.SHA,
			Message: message,
			Author:  item.Commit.Author.Name,
			Date:    date,
			URL:     item.HTMLURL,
		})
	}
	return commits, nil
}

// File is a repository file and its commit SHA.
type File struct {
	Path    string
	SHA     string
	Content []byte
}

// Commit identifies the commit created by a file update.
type Commit struct {
	SHA string
	URL string
}

// User returns the account behind the token.
func (c *Client) User(ctx context.Context) (User, error) {
	var user User
	if err := c.do(ctx, http.MethodGet, "/user", nil, &user); err != nil {
		return User{}, err
	}
	if user.Login == "" {
		return User{}, fmt.Errorf("GitHub returned an empty account name")
	}
	return user, nil
}

// GetRepo returns a repository, or ErrNotFound.
func (c *Client) GetRepo(ctx context.Context, fullName string) (Repo, error) {
	owner, repo, err := SplitRepo(fullName)
	if err != nil {
		return Repo{}, err
	}
	var result Repo
	if err := c.do(ctx, http.MethodGet, "/repos/"+escape(owner)+"/"+escape(repo), nil, &result); err != nil {
		return Repo{}, err
	}
	if result.FullName == "" {
		result.FullName = owner + "/" + repo
	}
	if result.DefaultBranch == "" {
		result.DefaultBranch = "main"
	}
	return result, nil
}

// CreatePrivateRepo creates a private repository owned by the authenticated
// account. auto_init gives the repository a branch so the first backup file can
// be written immediately.
func (c *Client) CreatePrivateRepo(ctx context.Context, name string) (Repo, error) {
	body := map[string]any{
		"name":        name,
		"private":     true,
		"auto_init":   true,
		"description": "Private Cure addon manager backups",
	}
	var result Repo
	if err := c.do(ctx, http.MethodPost, "/user/repos", body, &result); err != nil {
		return Repo{}, err
	}
	if result.FullName == "" {
		return Repo{}, fmt.Errorf("GitHub created the repository without returning its name")
	}
	if result.DefaultBranch == "" {
		result.DefaultBranch = "main"
	}
	return result, nil
}

// ReadFile returns a file from the default (or supplied) branch. Contents
// larger than GitHub's inline limit are fetched through the blob API.
func (c *Client) ReadFile(ctx context.Context, fullName, branch, path string) (File, error) {
	owner, repo, err := SplitRepo(fullName)
	if err != nil {
		return File{}, err
	}
	endpoint := "/repos/" + escape(owner) + "/" + escape(repo) + "/contents/" + escapePath(path)
	if branch != "" {
		endpoint += "?ref=" + url.QueryEscape(branch)
	}

	var meta struct {
		Type     string `json:"type"`
		Path     string `json:"path"`
		SHA      string `json:"sha"`
		Size     int64  `json:"size"`
		Encoding string `json:"encoding"`
		Content  string `json:"content"`
	}
	if err := c.do(ctx, http.MethodGet, endpoint, nil, &meta); err != nil {
		return File{}, err
	}
	if meta.Type != "" && meta.Type != "file" {
		return File{}, fmt.Errorf("%s is not a file", path)
	}
	if meta.Size > maxResponseBytes {
		return File{}, fmt.Errorf("backup file is too large (%d bytes)", meta.Size)
	}
	file := File{Path: meta.Path, SHA: meta.SHA}
	if file.Path == "" {
		file.Path = path
	}

	if meta.Content != "" && (meta.Encoding == "" || meta.Encoding == "base64") {
		decoded, err := decodeBase64(meta.Content)
		if err != nil {
			return File{}, fmt.Errorf("decode %s: %w", path, err)
		}
		file.Content = decoded
		return file, nil
	}
	if meta.SHA == "" {
		return File{}, fmt.Errorf("%s has no content", path)
	}

	// Files between 1 MB and 100 MB return metadata only; fetch the blob.
	var blob struct {
		Content  string `json:"content"`
		Encoding string `json:"encoding"`
		Size     int64  `json:"size"`
	}
	blobPath := "/repos/" + escape(owner) + "/" + escape(repo) + "/git/blobs/" + escape(meta.SHA)
	if err := c.do(ctx, http.MethodGet, blobPath, nil, &blob); err != nil {
		return File{}, err
	}
	if blob.Size > maxResponseBytes {
		return File{}, fmt.Errorf("backup file is too large (%d bytes)", blob.Size)
	}
	if blob.Encoding != "" && blob.Encoding != "base64" {
		return File{}, fmt.Errorf("GitHub returned unsupported file encoding %q", blob.Encoding)
	}
	decoded, err := decodeBase64(blob.Content)
	if err != nil {
		return File{}, fmt.Errorf("decode %s: %w", path, err)
	}
	file.Content = decoded
	return file, nil
}

// WriteFile creates or updates a repository file. Pass the SHA from ReadFile
// when the file already exists.
func (c *Client) WriteFile(ctx context.Context, fullName, branch, path, sha, message string, data []byte) (Commit, error) {
	owner, repo, err := SplitRepo(fullName)
	if err != nil {
		return Commit{}, err
	}
	body := struct {
		Message string `json:"message"`
		Content string `json:"content"`
		SHA     string `json:"sha,omitempty"`
		Branch  string `json:"branch,omitempty"`
	}{
		Message: message,
		Content: base64.StdEncoding.EncodeToString(data),
		SHA:     sha,
		Branch:  branch,
	}
	endpoint := "/repos/" + escape(owner) + "/" + escape(repo) + "/contents/" + escapePath(path)
	var result struct {
		Commit struct {
			SHA     string `json:"sha"`
			HTMLURL string `json:"html_url"`
		} `json:"commit"`
	}
	if err := c.do(ctx, http.MethodPut, endpoint, body, &result); err != nil {
		return Commit{}, err
	}
	return Commit{SHA: result.Commit.SHA, URL: result.Commit.HTMLURL}, nil
}

// SplitRepo validates an "owner/name" repository path.
func SplitRepo(fullName string) (string, string, error) {
	fullName = strings.TrimSpace(strings.TrimSuffix(fullName, "/"))
	owner, repo, ok := strings.Cut(fullName, "/")
	if !ok || owner == "" || repo == "" || strings.Contains(repo, "/") {
		return "", "", fmt.Errorf("repository must be written as owner/name")
	}
	if !validRepoPart(owner) || !validRepoPart(repo) {
		return "", "", fmt.Errorf("invalid repository name")
	}
	return owner, repo, nil
}

func validRepoPart(value string) bool {
	if len(value) > 100 {
		return false
	}
	for _, r := range value {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9':
		case r == '-', r == '_', r == '.':
		default:
			return false
		}
	}
	return true
}

func escape(value string) string {
	return url.PathEscape(value)
}

func escapePath(path string) string {
	parts := strings.Split(strings.TrimPrefix(path, "/"), "/")
	for i := range parts {
		parts[i] = url.PathEscape(parts[i])
	}
	return strings.Join(parts, "/")
}

func decodeBase64(value string) ([]byte, error) {
	// GitHub inserts newlines in base64 content.
	value = strings.Map(func(r rune) rune {
		switch r {
		case '\n', '\r', ' ', '\t':
			return -1
		default:
			return r
		}
	}, value)
	return base64.StdEncoding.DecodeString(value)
}

func (c *Client) do(ctx context.Context, method, endpoint string, body any, result any) error {
	base := strings.TrimSuffix(c.BaseURL, "/")
	if base == "" {
		base = DefaultBaseURL
	}
	var reader io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return err
		}
		reader = bytes.NewReader(data)
	}
	req, err := http.NewRequestWithContext(ctx, method, base+endpoint, reader)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("Authorization", "Bearer "+c.Token)
	req.Header.Set("User-Agent", "cure")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	client := c.HTTP
	if client == nil {
		client = &http.Client{Timeout: 45 * time.Second}
	}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("GitHub request failed: %w", err)
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes+1))
	if err != nil {
		return fmt.Errorf("read GitHub response: %w", err)
	}
	if len(data) > maxResponseBytes {
		return fmt.Errorf("GitHub response is too large")
	}

	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return apiError(resp.StatusCode, data, resp.Header)
	}
	if result == nil || len(data) == 0 {
		return nil
	}
	if err := json.Unmarshal(data, result); err != nil {
		return fmt.Errorf("parse GitHub response: %w", err)
	}
	return nil
}

func apiError(status int, data []byte, header http.Header) error {
	var payload struct {
		Message string `json:"message"`
	}
	_ = json.Unmarshal(data, &payload)
	message := strings.TrimSpace(payload.Message)
	required := strings.TrimSpace(header.Get("X-Accepted-GitHub-Permissions"))
	if required != "" {
		message += " (GitHub requires " + required + ")"
	}
	switch status {
	case http.StatusUnauthorized:
		return fmt.Errorf("%w: %s", ErrUnauthorized, messageOr(message, "check the token and sign in again"))
	case http.StatusForbidden:
		return fmt.Errorf("%w: %s", ErrForbidden, messageOr(message,
			"install the Cure GitHub App on the repository and grant Contents read/write access"))
	case http.StatusNotFound:
		return fmt.Errorf("%w: %s", ErrNotFound, messageOr(message,
			"the repository or file does not exist, or the Cure GitHub App is not installed on it"))
	default:
		if message == "" {
			message = http.StatusText(status)
		}
		return fmt.Errorf("GitHub returned %d: %s", status, message)
	}
}

func messageOr(message, fallback string) string {
	if message == "" {
		return fallback
	}
	return message
}
