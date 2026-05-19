package gist

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"blogtalk/internal/topics"
)

func TestCreateGist(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/gists" {
			t.Fatalf("request = %s %s; want POST /gists", r.Method, r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer test-token" {
			t.Fatalf("Authorization = %q", got)
		}

		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatalf("decode body: %v", err)
		}
		files := body["files"].(map[string]any)
		file := files["blogtalk-test.json"].(map[string]any)
		if file["content"] != "[]" {
			t.Fatalf("file content = %q", file["content"])
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"abc123","html_url":"https://gist.github.com/me/abc123"}`))
	}))
	defer server.Close()

	client := NewClient(Config{Token: "test-token", APIURL: server.URL, HTTPClient: server.Client()})
	created, err := client.Create(context.Background(), "blogtalk-test.json", "[]", false)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if created.ID != "abc123" || created.HTMLURL == "" {
		t.Fatalf("created gist = %#v", created)
	}
}

func TestFilePersisterUpdatesGistFile(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPatch || r.URL.Path != "/gists/abc123" {
			t.Fatalf("request = %s %s; want PATCH /gists/abc123", r.Method, r.URL.Path)
		}

		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatalf("decode body: %v", err)
		}
		files := body["files"].(map[string]any)
		file := files["blogtalk-test.json"].(map[string]any)
		content := file["content"].(string)
		if !strings.Contains(content, `"title": "Post about AI"`) {
			t.Fatalf("content = %s", content)
		}

		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client := NewClient(Config{APIURL: server.URL, HTTPClient: server.Client()})
	persister := client.FilePersister("abc123", "blogtalk-test.json")
	err := persister.Save(context.Background(), []topics.Topic{{
		ID:    1,
		Title: "Post about AI",
		Responses: []topics.Response{{
			Name:     "Ada",
			Response: "Interesting post",
		}},
	}})
	if err != nil {
		t.Fatalf("Save: %v", err)
	}
}
