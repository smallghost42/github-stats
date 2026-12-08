package httpclient

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func response(status int, body string) *http.Response {
	return &http.Response{
		StatusCode: status,
		Body:       io.NopCloser(strings.NewReader(body)),
		Header:     make(http.Header),
	}
}

func TestGraphQLRequest(t *testing.T) {
	var captured *http.Request
	var capturedBody []byte
	client := New("secret")
	client.http.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		captured = r
		capturedBody, _ = io.ReadAll(r.Body)
		return response(200, `{"data":{}}`), nil
	})

	status, body, err := client.GraphQL(context.Background(), "query { viewer { login } }", map[string]string{"from": "2020"})
	if err != nil {
		t.Fatal(err)
	}
	if status != 200 || string(body) != `{"data":{}}` {
		t.Fatalf("unexpected response: %d %q", status, body)
	}
	if captured.Method != http.MethodPost {
		t.Fatalf("method = %s", captured.Method)
	}
	if captured.URL.String() != "https://api.github.com/graphql" {
		t.Fatalf("url = %s", captured.URL)
	}
	if got := captured.Header.Get("Authorization"); got != "Bearer secret" {
		t.Fatalf("authorization = %q", got)
	}
	if got := captured.Header.Get("Content-Type"); got != "application/json" {
		t.Fatalf("content-type = %q", got)
	}
	if got := captured.Header.Get("X-GitHub-Api-Version"); got != "" {
		t.Fatalf("graphql should not send the REST version header, got %q", got)
	}

	var payload struct {
		Query     string            `json:"query"`
		Variables map[string]string `json:"variables"`
	}
	if err := json.Unmarshal(capturedBody, &payload); err != nil {
		t.Fatal(err)
	}
	if payload.Query != "query { viewer { login } }" || payload.Variables["from"] != "2020" {
		t.Fatalf("unexpected payload: %+v", payload)
	}
}

func TestRESTRequest(t *testing.T) {
	var captured *http.Request
	client := New("secret")
	client.http.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		captured = r
		return response(204, ""), nil
	})

	status, body, err := client.REST(context.Background(), "https://api.github.com/repos/a/b/traffic/views")
	if err != nil {
		t.Fatal(err)
	}
	if status != 204 || len(body) != 0 {
		t.Fatalf("unexpected response: %d %q", status, body)
	}
	if captured.Method != http.MethodGet {
		t.Fatalf("method = %s", captured.Method)
	}
	if got := captured.Header.Get("X-GitHub-Api-Version"); got != apiVersion {
		t.Fatalf("version header = %q, want %q", got, apiVersion)
	}
	if got := captured.Header.Get("Authorization"); got != "Bearer secret" {
		t.Fatalf("authorization = %q", got)
	}
}

func TestTransportErrorRetries(t *testing.T) {
	attempts := 0
	client := New("secret")
	client.http.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		attempts++
		if attempts < 3 {
			return nil, errors.New("connection reset")
		}
		return response(200, "ok"), nil
	})

	status, body, err := client.REST(context.Background(), "https://api.github.com/user/emails")
	if err != nil {
		t.Fatal(err)
	}
	if attempts != 3 {
		t.Fatalf("attempts = %d, want 3", attempts)
	}
	if status != 200 || string(body) != "ok" {
		t.Fatalf("unexpected response: %d %q", status, body)
	}
}

func TestTransportErrorExhaustsRetries(t *testing.T) {
	client := New("secret")
	client.http.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		return nil, errors.New("connection reset")
	})

	if _, _, err := client.REST(context.Background(), "https://api.github.com/user/emails"); err == nil {
		t.Fatal("expected an error after retries")
	}
}
