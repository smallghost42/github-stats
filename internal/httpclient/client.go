package httpclient

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const apiVersion = "2026-03-10"

// Client is a small GitHub API client. It retries transport errors but leaves
// rate-limit handling to the caller.
type Client struct {
	http    *http.Client
	token   string
	bearer  string
	BaseURL string
}

func New(token string) *Client {
	return NewWithBaseURL(token, "https://api.github.com")
}

func NewWithBaseURL(token, baseURL string) *Client {
	return &Client{
		http:    &http.Client{Timeout: 60 * time.Second},
		token:   token,
		bearer:  "Bearer " + token,
		BaseURL: strings.TrimSuffix(baseURL, "/"),
	}
}

func (c *Client) Token() string { return c.token }

func (c *Client) GraphQL(ctx context.Context, query string, variables any) (int, []byte, error) {
	payload, err := json.Marshal(struct {
		Query     string `json:"query"`
		Variables any    `json:"variables"`
	}{Query: query, Variables: variables})
	if err != nil {
		return 0, nil, err
	}
	return c.do(ctx, c.BaseURL+"/graphql", payload, false)
}

func (c *Client) REST(ctx context.Context, url string) (int, []byte, error) {
	return c.do(ctx, url, nil, true)
}

// RESTPath issues a GET against the configured API base URL.
func (c *Client) RESTPath(ctx context.Context, path string) (int, []byte, error) {
	return c.do(ctx, c.BaseURL+path, nil, true)
}

func (c *Client) do(ctx context.Context, url string, body []byte, versionHeader bool) (int, []byte, error) {
	var lastErr error
	for attempt := 0; attempt < 3; attempt++ {
		method := http.MethodGet
		var reader io.Reader
		if body != nil {
			method = http.MethodPost
			reader = bytes.NewReader(body)
		}
		req, err := http.NewRequestWithContext(ctx, method, url, reader)
		if err != nil {
			return 0, nil, err
		}
		req.Header.Set("Authorization", c.bearer)
		req.Header.Set("Content-Type", "application/json")
		if versionHeader {
			req.Header.Set("X-GitHub-Api-Version", apiVersion)
		}

		resp, err := c.http.Do(req)
		if err != nil {
			lastErr = err
			select {
			case <-ctx.Done():
				return 0, nil, ctx.Err()
			case <-time.After(time.Duration(attempt+1) * 200 * time.Millisecond):
			}
			continue
		}
		data, readErr := io.ReadAll(resp.Body)
		resp.Body.Close()
		if readErr != nil {
			lastErr = readErr
			continue
		}
		return resp.StatusCode, data, nil
	}
	return 0, nil, fmt.Errorf("request failed: %w", lastErr)
}
