package stats

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/smallghost42/github-stats/internal/httpclient"
	"github.com/smallghost42/github-stats/internal/logging"
)

func TestCollector(t *testing.T) {
	var gitCalls []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/graphql":
			var payload struct {
				Query     string `json:"query"`
				Variables struct {
					From string `json:"from"`
					To   string `json:"to"`
				} `json:"variables"`
			}
			if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
				t.Errorf("decode request: %v", err)
				return
			}
			if payload.Query == basicInfoQuery {
				io.WriteString(w, `{"data":{"viewer":{"login":"alice","name":"Alice","followers":{"totalCount":42},"contributionsCollection":{"contributionYears":[2024]}}}}`)
				return
			}
			if payload.Variables.From != "2024-01-01T00:00:00Z" || payload.Variables.To != "2025-01-01T00:00:00Z" {
				t.Errorf("unexpected range: %+v", payload.Variables)
			}
			io.WriteString(w, `{"data":{"viewer":{"contributionsCollection":{
				"totalRepositoryContributions":2,
				"totalIssueContributions":3,
				"totalCommitContributions":4,
				"totalPullRequestContributions":5,
				"totalPullRequestReviewContributions":6,
				"commitContributionsByRepository":[
					{"repository":{"nameWithOwner":"alice/alpha","stargazerCount":10,"forkCount":2,"isPrivate":false,"languages":{"edges":[{"size":300,"node":{"name":"Go","color":"#00ADD8"}},{"size":100,"node":{"name":"C","color":null}}]}}},
					{"repository":{"nameWithOwner":"alice/beta","stargazerCount":5,"forkCount":1,"isPrivate":true,"languages":null}}
				]}}}}`)
		case "/user/emails":
			io.WriteString(w, `[{"email":"alice@example.com"},{"email":"alice@users.noreply.github.com"}]`)
		case "/repos/alice/alpha/traffic/views":
			io.WriteString(w, `{"count":900,"uniques":1}`)
		case "/repos/alice/beta/traffic/views":
			io.WriteString(w, `{"count":100}`)
		case "/repos/alice/alpha/stats/contributors":
			w.WriteHeader(http.StatusAccepted)
			io.WriteString(w, `[]`)
		case "/repos/alice/beta/stats/contributors":
			io.WriteString(w, `[
				{"author":{"login":"alice"},"weeks":[{"a":3,"d":4}]},
				{"author":{"login":"someone"},"weeks":[{"a":100,"d":100}]}
			]`)
		default:
			t.Errorf("unexpected path: %s", r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()

	client := httpclient.NewWithBaseURL("secret", server.URL)
	collector := NewCollector(client, logging.New(io.Discard, slog.LevelError), 0)
	collector.gitLines = func(ctx context.Context, login, token, repo string, emails []string) (uint32, error) {
		gitCalls = append(gitCalls, login+":"+token+":"+repo)
		if login != "alice" || token != "secret" || repo != "alice/alpha" {
			t.Errorf("unexpected git args: %s %s %s %v", login, token, repo, emails)
		}
		if len(emails) != 2 || emails[0] != "alice@example.com" {
			t.Errorf("unexpected emails: %v", emails)
		}
		return 42, nil
	}

	got, err := collector.Collect(context.Background())
	if err != nil {
		t.Fatal(err)
	}

	if got.User != "alice" || got.Name != "Alice" || got.Followers != 42 {
		t.Fatalf("unexpected user info: %+v", got)
	}
	if len(got.Emails) != 2 {
		t.Fatalf("unexpected emails: %v", got.Emails)
	}
	if got.RepoContributions != 2 || got.IssueContributions != 3 || got.CommitContributions != 4 || got.PRContributions != 5 || got.ReviewContributions != 6 {
		t.Fatalf("unexpected contributions: %+v", got)
	}
	if len(got.Repositories) != 2 {
		t.Fatalf("unexpected repositories: %+v", got.Repositories)
	}
	if got.Repositories[0].Name != "alice/alpha" || got.Repositories[0].Views != 900 {
		t.Fatalf("repositories should be sorted by views: %+v", got.Repositories)
	}
	if got.Repositories[0].LinesChanged != 42 {
		t.Fatalf("alpha should use the git fallback: %+v", got.Repositories[0])
	}
	if got.Repositories[1].LinesChanged != 7 {
		t.Fatalf("beta should use API line data: %+v", got.Repositories[1])
	}
	if len(gitCalls) != 1 {
		t.Fatalf("git fallback calls = %v", gitCalls)
	}
	if len(got.Repositories[0].Languages) != 2 || got.Repositories[0].Languages[0].Name != "Go" {
		t.Fatalf("unexpected languages: %+v", got.Repositories[0].Languages)
	}
	if got.Repositories[1].Languages != nil {
		t.Fatalf("beta languages should stay null: %+v", got.Repositories[1].Languages)
	}
}

func TestCollectorInvalidBasicInfo(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer server.Close()

	client := httpclient.NewWithBaseURL("secret", server.URL)
	collector := NewCollector(client, logging.New(io.Discard, slog.LevelError), 0)
	if _, err := collector.Collect(context.Background()); err == nil {
		t.Fatal("expected an error")
	}
}
