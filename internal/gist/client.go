package gist

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"blogtalk/internal/topics"
)

type Config struct {
	Token      string
	APIURL     string
	HTTPClient *http.Client
}

type Client struct {
	token      string
	apiURL     string
	httpClient *http.Client
}

type Gist struct {
	ID      string
	HTMLURL string
}

func NewClient(config Config) *Client {
	apiURL := strings.TrimRight(config.APIURL, "/")
	if apiURL == "" {
		apiURL = "https://api.github.com"
	}

	httpClient := config.HTTPClient
	if httpClient == nil {
		httpClient = http.DefaultClient
	}

	return &Client{
		token:      config.Token,
		apiURL:     apiURL,
		httpClient: httpClient,
	}
}

func (c *Client) Create(ctx context.Context, filename, content string, public bool) (Gist, error) {
	var response struct {
		ID      string `json:"id"`
		HTMLURL string `json:"html_url"`
	}

	err := c.do(ctx, http.MethodPost, "/gists", map[string]any{
		"description": "Blogtalk discussion data",
		"public":      public,
		"files": map[string]any{
			filename: map[string]string{"content": content},
		},
	}, &response)
	if err != nil {
		return Gist{}, err
	}

	return Gist{ID: response.ID, HTMLURL: response.HTMLURL}, nil
}

func (c *Client) UpdateFile(ctx context.Context, gistID, filename, content string) error {
	return c.do(ctx, http.MethodPatch, "/gists/"+gistID, map[string]any{
		"files": map[string]any{
			filename: map[string]string{"content": content},
		},
	}, nil)
}

func (c *Client) FilePersister(gistID, filename string) topics.Persister {
	return filePersister{
		client:   c,
		gistID:   gistID,
		filename: filename,
	}
}

func (c *Client) do(ctx context.Context, method, path string, body any, out any) error {
	var requestBody io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("marshal request: %w", err)
		}
		requestBody = bytes.NewReader(data)
	}

	req, err := http.NewRequestWithContext(ctx, method, c.apiURL+path, requestBody)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		data, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		return fmt.Errorf("github %s %s returned %s: %s", method, path, resp.Status, strings.TrimSpace(string(data)))
	}

	if out == nil {
		return nil
	}
	if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
		return fmt.Errorf("decode response: %w", err)
	}
	return nil
}

type filePersister struct {
	client   *Client
	gistID   string
	filename string
}

func (p filePersister) Save(ctx context.Context, topicList []topics.Topic) error {
	content, err := topics.Marshal(topicList)
	if err != nil {
		return err
	}
	return p.client.UpdateFile(ctx, p.gistID, p.filename, content)
}
