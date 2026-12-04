package cloud

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestClientUserAndRepo(t *testing.T) {
	var authorization string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authorization = r.Header.Get("Authorization")
		switch r.URL.Path {
		case "/user":
			writeJSON(t, w, map[string]any{"login": "alex", "name": "Alex"})
		case "/repos/alex/cure":
			writeJSON(t, w, map[string]any{
				"full_name":      "alex/cure",
				"private":        true,
				"default_branch": "trunk",
				"html_url":       "https://github.com/alex/cure",
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	client := NewClient("secret")
	client.BaseURL = server.URL

	user, err := client.User(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if user.Login != "alex" {
		t.Errorf("login = %q", user.Login)
	}
	if authorization != "Bearer secret" {
		t.Errorf("authorization = %q", authorization)
	}

	repo, err := client.GetRepo(t.Context(), "alex/cure")
	if err != nil {
		t.Fatal(err)
	}
	if repo.FullName != "alex/cure" || !repo.Private || repo.DefaultBranch != "trunk" {
		t.Errorf("repo = %+v", repo)
	}
}

func TestClientCreatesPrivateRepo(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/user/repos" {
			http.NotFound(w, r)
			return
		}
		var body struct {
			Name     string `json:"name"`
			Private  bool   `json:"private"`
			AutoInit bool   `json:"auto_init"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		if body.Name != "cure-backup" || !body.Private || !body.AutoInit {
			t.Errorf("request = %+v", body)
		}
		writeJSON(t, w, map[string]any{
			"full_name":      "alex/cure-backup",
			"private":        true,
			"default_branch": "main",
		})
	}))
	defer server.Close()

	client := NewClient("secret")
	client.BaseURL = server.URL
	repo, err := client.CreatePrivateRepo(t.Context(), "cure-backup")
	if err != nil {
		t.Fatal(err)
	}
	if repo.FullName != "alex/cure-backup" || !repo.Private || repo.DefaultBranch != "main" {
		t.Errorf("repo = %+v", repo)
	}
}

func TestClientReadsAndWritesFile(t *testing.T) {
	payload := []byte(`{"format":"cure-cloud-backup"}`)
	var wrote bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/repos/alex/cure/contents/cure-backup.json" {
			http.NotFound(w, r)
			return
		}
		switch r.Method {
		case http.MethodGet:
			if r.URL.Query().Get("ref") != "main" {
				t.Errorf("ref = %q", r.URL.Query().Get("ref"))
			}
			writeJSON(t, w, map[string]any{
				"type":     "file",
				"path":     "cure-backup.json",
				"sha":      "abc123",
				"size":     len(payload),
				"encoding": "base64",
				"content":  base64.StdEncoding.EncodeToString(payload),
			})
		case http.MethodPut:
			var body struct {
				Message string `json:"message"`
				Content string `json:"content"`
				SHA     string `json:"sha"`
				Branch  string `json:"branch"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatal(err)
			}
			data, err := base64.StdEncoding.DecodeString(body.Content)
			if err != nil {
				t.Fatal(err)
			}
			if string(data) != string(payload) || body.SHA != "abc123" || body.Branch != "main" {
				t.Errorf("write = %+v", body)
			}
			wrote = true
			writeJSON(t, w, map[string]any{
				"commit": map[string]any{"sha": "def456", "html_url": "https://github.com/alex/cure/commit/def456"},
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	client := NewClient("secret")
	client.BaseURL = server.URL
	file, err := client.ReadFile(t.Context(), "alex/cure", "main", "cure-backup.json")
	if err != nil {
		t.Fatal(err)
	}
	if file.SHA != "abc123" || string(file.Content) != string(payload) {
		t.Errorf("file = %+v", file)
	}

	commit, err := client.WriteFile(t.Context(), "alex/cure", "main", "cure-backup.json", file.SHA, "backup", payload)
	if err != nil {
		t.Fatal(err)
	}
	if !wrote || commit.SHA != "def456" || !strings.Contains(commit.URL, "def456") {
		t.Errorf("commit = %+v", commit)
	}
}

func TestClientReadsLargeFileThroughBlob(t *testing.T) {
	payload := []byte(strings.Repeat("x", 2048))
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/repos/alex/cure/contents/cure-backup.json":
			writeJSON(t, w, map[string]any{
				"type":     "file",
				"path":     "cure-backup.json",
				"sha":      "blob123",
				"size":     len(payload),
				"encoding": "none",
				"content":  "",
			})
		case "/repos/alex/cure/git/blobs/blob123":
			writeJSON(t, w, map[string]any{
				"size":     len(payload),
				"encoding": "base64",
				"content":  base64.StdEncoding.EncodeToString(payload),
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	client := NewClient("secret")
	client.BaseURL = server.URL
	file, err := client.ReadFile(t.Context(), "alex/cure", "main", "cure-backup.json")
	if err != nil {
		t.Fatal(err)
	}
	if string(file.Content) != string(payload) {
		t.Error("blob content did not match")
	}
}

func TestClientMapsErrors(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/repos/alex/missing":
			w.WriteHeader(http.StatusNotFound)
			writeJSON(t, w, map[string]any{"message": "Not Found"})
		case "/user":
			w.WriteHeader(http.StatusUnauthorized)
			writeJSON(t, w, map[string]any{"message": "Bad credentials"})
		default:
			w.WriteHeader(http.StatusForbidden)
			writeJSON(t, w, map[string]any{"message": "Resource not accessible by personal access token"})
		}
	}))
	defer server.Close()

	client := NewClient("secret")
	client.BaseURL = server.URL

	if _, err := client.GetRepo(t.Context(), "alex/missing"); !errors.Is(err, ErrNotFound) {
		t.Errorf("missing repo error = %v", err)
	}
	if _, err := client.User(t.Context()); !errors.Is(err, ErrUnauthorized) {
		t.Errorf("user error = %v", err)
	}
	if _, err := client.GetRepo(t.Context(), "alex/forbidden"); !errors.Is(err, ErrForbidden) {
		t.Errorf("forbidden error = %v", err)
	}
}

func TestClientListsFileCommits(t *testing.T) {
	var query string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/repos/alex/cure/commits" {
			http.NotFound(w, r)
			return
		}
		query = r.URL.RawQuery
		writeJSON(t, w, []any{
			map[string]any{
				"sha": "abc123",
				"commit": map[string]any{
					"message": "Cure backup 2026-12-02T10:00:00Z\n\nlong body",
					"author":  map[string]any{"name": "Alex", "date": "2026-12-02T10:00:00Z"},
				},
				"html_url": "https://github.com/alex/cure/commit/abc123",
			},
			map[string]any{
				"sha": "def456",
				"commit": map[string]any{
					"message": "Cure backup 2026-12-01T10:00:00Z",
					"author":  map[string]any{"name": "Alex"},
					"committer": map[string]any{
						"date": "2026-12-01T10:01:00Z",
					},
				},
				"html_url": "https://github.com/alex/cure/commit/def456",
			},
		})
	}))
	defer server.Close()

	client := NewClient("secret")
	client.BaseURL = server.URL
	commits, err := client.ListFileCommits(t.Context(), "alex/cure", "cure-backup.json", 30)
	if err != nil {
		t.Fatal(err)
	}
	if len(commits) != 2 {
		t.Fatalf("commits = %+v", commits)
	}
	if commits[0].SHA != "abc123" || commits[0].Message != "Cure backup 2026-12-02T10:00:00Z" ||
		commits[0].Author != "Alex" || commits[0].Date != "2026-12-02T10:00:00Z" ||
		!strings.Contains(commits[0].URL, "abc123") {
		t.Errorf("commit = %+v", commits[0])
	}
	if commits[1].Date != "2026-12-01T10:01:00Z" {
		t.Errorf("committer date fallback = %q", commits[1].Date)
	}
	queryValues := rQuery(t, query)
	if queryValues.Get("path") != "cure-backup.json" || queryValues.Get("per_page") != "30" {
		t.Errorf("query = %q", query)
	}
}

func rQuery(t *testing.T, raw string) url.Values {
	t.Helper()
	values, err := url.ParseQuery(raw)
	if err != nil {
		t.Fatal(err)
	}
	return values
}

func TestSplitRepo(t *testing.T) {
	tests := []struct {
		input string
		owner string
		repo  string
		ok    bool
	}{
		{"alex/cure", "alex", "cure", true},
		{"alex/cure-backup", "alex", "cure-backup", true},
		{"alex", "", "", false},
		{"alex/", "", "", false},
		{"/cure", "", "", false},
		{"alex/cure/extra", "", "", false},
		{"alex/cur e", "", "", false},
	}
	for _, test := range tests {
		owner, repo, err := SplitRepo(test.input)
		if test.ok && (err != nil || owner != test.owner || repo != test.repo) {
			t.Errorf("SplitRepo(%q) = %q, %q, %v", test.input, owner, repo, err)
		}
		if !test.ok && err == nil {
			t.Errorf("SplitRepo(%q) should fail", test.input)
		}
	}
}

func writeJSON(t *testing.T, w http.ResponseWriter, value any) {
	t.Helper()
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(value); err != nil {
		t.Fatal(err)
	}
}
