package app

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync"
	"testing"
	"time"
)

type fakeCommit struct {
	SHA     string
	Message string
	Date    string
	URL     string
}

type fakeGitHub struct {
	server      *httptest.Server
	mu          sync.Mutex
	repoExists  bool
	repoPrivate bool
	files       map[string][]byte
	revisions   map[string][]byte
	history     []fakeCommit
	sha         string
	commits     int
}

func newFakeGitHub(t *testing.T) *fakeGitHub {
	t.Helper()
	fake := &fakeGitHub{
		repoPrivate: true,
		files:       make(map[string][]byte),
		revisions:   make(map[string][]byte),
		sha:         "sha-1",
	}
	fake.server = httptest.NewServer(http.HandlerFunc(fake.handle))
	t.Cleanup(fake.server.Close)
	return fake
}

func (f *fakeGitHub) handle(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()

	if r.Header.Get("Authorization") != "Bearer test-token" {
		writeJSONResponse(w, http.StatusUnauthorized, map[string]any{"message": "Bad credentials"})
		return
	}
	switch {
	case r.Method == http.MethodGet && r.URL.Path == "/user":
		writeJSONResponse(w, http.StatusOK, map[string]any{"login": "alex"})
	case r.Method == http.MethodGet && r.URL.Path == "/repos/alex/cure-backup":
		if !f.repoExists {
			writeJSONResponse(w, http.StatusNotFound, map[string]any{"message": "Not Found"})
			return
		}
		writeJSONResponse(w, http.StatusOK, map[string]any{
			"full_name":      "alex/cure-backup",
			"private":        f.repoPrivate,
			"default_branch": "main",
			"html_url":       "https://github.com/alex/cure-backup",
		})
	case r.Method == http.MethodGet && r.URL.Path == "/repos/alex/cure-backup/commits":
		if r.URL.Query().Get("path") != "cure-backup.json" {
			writeJSONResponse(w, http.StatusBadRequest, map[string]any{"message": "unexpected path"})
			return
		}
		items := make([]map[string]any, 0, len(f.history))
		for _, commit := range f.history {
			items = append(items, map[string]any{
				"sha": commit.SHA,
				"commit": map[string]any{
					"message": commit.Message,
					"author":  map[string]any{"name": "Alex", "date": commit.Date},
				},
				"html_url": commit.URL,
			})
		}
		if raw := r.URL.Query().Get("per_page"); raw != "" {
			limit, err := strconv.Atoi(raw)
			if err != nil || limit < 0 {
				writeJSONResponse(w, http.StatusBadRequest, map[string]any{"message": "bad per_page"})
				return
			}
			if len(items) > limit {
				items = items[:limit]
			}
		}
		writeJSONResponse(w, http.StatusOK, items)
	case r.Method == http.MethodPost && r.URL.Path == "/user/repos":
		var body struct {
			Name    string `json:"name"`
			Private bool   `json:"private"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeJSONResponse(w, http.StatusBadRequest, map[string]any{"message": err.Error()})
			return
		}
		if body.Name != "cure-backup" || !body.Private {
			writeJSONResponse(w, http.StatusUnprocessableEntity, map[string]any{"message": "bad repository"})
			return
		}
		f.repoExists = true
		writeJSONResponse(w, http.StatusCreated, map[string]any{
			"full_name":      "alex/cure-backup",
			"private":        true,
			"default_branch": "main",
		})
	case r.URL.Path == "/repos/alex/cure-backup/contents/cure-backup.json":
		switch r.Method {
		case http.MethodGet:
			var data []byte
			var ok bool
			ref := r.URL.Query().Get("ref")
			switch ref {
			case "", "main":
				data, ok = f.files["cure-backup.json"]
			default:
				data, ok = f.revisions[ref]
			}
			if !ok {
				writeJSONResponse(w, http.StatusNotFound, map[string]any{"message": "Not Found"})
				return
			}
			writeJSONResponse(w, http.StatusOK, map[string]any{
				"type":     "file",
				"path":     "cure-backup.json",
				"sha":      f.sha,
				"size":     len(data),
				"encoding": "base64",
				"content":  base64.StdEncoding.EncodeToString(data),
			})
		case http.MethodPut:
			var body struct {
				Content string `json:"content"`
				SHA     string `json:"sha"`
				Message string `json:"message"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				writeJSONResponse(w, http.StatusBadRequest, map[string]any{"message": err.Error()})
				return
			}
			data, err := base64.StdEncoding.DecodeString(body.Content)
			if err != nil {
				writeJSONResponse(w, http.StatusBadRequest, map[string]any{"message": err.Error()})
				return
			}
			f.commits++
			commitSHA := fmt.Sprintf("%040x", f.commits)
			f.files["cure-backup.json"] = data
			f.revisions[commitSHA] = append([]byte(nil), data...)
			f.sha = fmt.Sprintf("sha-%d", f.commits+1)
			commit := fakeCommit{
				SHA:     commitSHA,
				Message: body.Message,
				Date:    time.Date(2026, 12, 1, 12, f.commits, 0, 0, time.UTC).Format(time.RFC3339),
				URL:     "https://github.com/alex/cure-backup/commit/" + commitSHA,
			}
			f.history = append([]fakeCommit{commit}, f.history...)
			writeJSONResponse(w, http.StatusOK, map[string]any{
				"commit": map[string]any{
					"sha":      commitSHA,
					"html_url": commit.URL,
				},
			})
		default:
			http.NotFound(w, r)
		}
	default:
		http.NotFound(w, r)
	}
}

func writeJSONResponse(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
