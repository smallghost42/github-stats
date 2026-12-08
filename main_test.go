package main

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/smallghost42/github-stats/internal/stats"
)

func TestSplitList(t *testing.T) {
	got := splitList(" a , b\tc\r\nd|e\"f'g ", " ,\t\r\n|\"'")
	want := []string{"a", "b", "c", "d", "e", "f", "g"}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %v, want %v", got, want)
		}
	}
}

func TestSplitListLanguagesKeepSpaces(t *testing.T) {
	got := splitList("Go, C++, Rust", ",\t\r\n|\"'")
	want := []string{"Go", "C++", "Rust"}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %v, want %v", got, want)
		}
	}
}

func TestMarshalJSON(t *testing.T) {
	data, err := marshalJSON(initJSONForTest())
	if err != nil {
		t.Fatal(err)
	}
	if !json.Valid(data) {
		t.Fatalf("invalid JSON: %q", data)
	}
	if strings.HasSuffix(string(data), "\n") {
		t.Fatalf("unexpected trailing newline: %q", data)
	}
	if !strings.HasPrefix(string(data), "{\n  \"repositories\": [") {
		t.Fatalf("unexpected indentation or field order: %q", data)
	}
	if strings.Contains(string(data), `\u003c`) {
		t.Fatalf("HTML escaping should be disabled: %q", data)
	}
}

func TestInitFromJSON(t *testing.T) {
	stats, err := initFromJSON([]byte(`{
		"repositories": [],
		"user": "alice",
		"name": "<Alice>",
		"emails": ["a@example.com"],
		"unknown": true
	}`))
	if err != nil {
		t.Fatal(err)
	}
	if stats.User != "alice" || stats.Name != "<Alice>" || len(stats.Emails) != 1 {
		t.Fatalf("unexpected stats: %+v", stats)
	}
	if stats.Repositories == nil || len(stats.Repositories) != 0 {
		t.Fatalf("repositories should be an empty non-nil slice: %+v", stats.Repositories)
	}
}

func TestInitFromJSONRejectsMissingRequired(t *testing.T) {
	cases := []string{
		`{"repositories": [], "user": "alice", "emails": []}`,
		`{"repositories": null, "user": "alice", "name": "A", "emails": []}`,
		`{"repositories": [{"name": "a/b", "stars": 1, "forks": 0, "languages": null, "lines_changed": 0, "views": 0}], "user": "a", "name": "A", "emails": []}`,
		`{"repositories": [{"name": "a/b", "stars": 1, "forks": 0, "languages": [{"name": "Go"}], "lines_changed": 0, "views": 0, "private": false}], "user": "a", "name": "A", "emails": []}`,
	}
	for _, input := range cases {
		if _, err := initFromJSON([]byte(input)); err == nil {
			t.Fatalf("expected error for %s", input)
		}
	}
}

func initJSONForTest() stats.Statistics {
	return stats.Statistics{
		Repositories: []stats.Repository{},
		User:         "alice",
		Name:         "<Alice>",
		Emails:       []string{"a@example.com"},
	}
}
