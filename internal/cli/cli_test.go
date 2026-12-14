package cli

import (
	"bytes"
	"strings"
	"testing"
)

func TestParsePrecedence(t *testing.T) {
	args, err := Parse([]string{"github-stats", "--max-retries", "9"}, []string{"MAX_RETRIES=5", "ACCESS_TOKEN=env"})
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if args.MaxRetries != 9 {
		t.Errorf("MaxRetries = %d, want 9 (CLI wins)", args.MaxRetries)
	}
	if args.AccessToken != "env" {
		t.Errorf("AccessToken = %q, want env", args.AccessToken)
	}
}

func TestParseEnvironment(t *testing.T) {
	args, err := Parse([]string{"github-stats", "--version"}, []string{"ACCESS_TOKEN=abc", "MAX_RETRIES=5", "EXCLUDE_PRIVATE=true"})
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if args.AccessToken != "abc" {
		t.Errorf("AccessToken = %q, want abc", args.AccessToken)
	}
	if args.MaxRetries != 5 {
		t.Errorf("MaxRetries = %d, want 5", args.MaxRetries)
	}
	if !args.ExcludePrivate {
		t.Error("ExcludePrivate = false, want true")
	}
}

func TestParseBoolFalse(t *testing.T) {
	args, err := Parse([]string{"github-stats", "--version"}, []string{"SILENT=false"})
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if args.Silent {
		t.Error("Silent = true, want false")
	}
	if !args.IsSet("silent") {
		t.Error("silent should be marked as set")
	}
}

func TestParseOptionNames(t *testing.T) {
	args, err := Parse([]string{"github-stats", "--ACCESS-TOKEN", "t", "--json-input-file", "in.json"}, nil)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if args.AccessToken != "t" || args.JSONInputFile != "in.json" {
		t.Errorf("unexpected args: %+v", args)
	}
}

func TestParseHelp(t *testing.T) {
	if _, err := Parse([]string{"github-stats", "--help"}, nil); err != ErrHelp {
		t.Fatalf("Parse(--help) error = %v, want ErrHelp", err)
	}
	if _, err := Parse([]string{"github-stats", "-h"}, nil); err != ErrHelp {
		t.Fatalf("Parse(-h) error = %v, want ErrHelp", err)
	}
}

func TestParseErrors(t *testing.T) {
	tests := []struct {
		name string
		argv []string
		want string
	}{
		{"unknown", []string{"github-stats", "--nope"}, "Unknown argument: '--nope'"},
		{"short", []string{"github-stats", "-x"}, "Unknown argument: '-x'"},
		{"duplicate", []string{"github-stats", "--silent", "--silent", "--version"}, "Unknown argument: '--silent'"},
		{"missing value", []string{"github-stats", "--access-token"}, "Missing required value for argument --access-token access_token"},
		{"no input", []string{"github-stats"}, "You must pass an input file or a GitHub token."},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Parse(tt.argv, nil)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("error = %v, want containing %q", err, tt.want)
			}
		})
	}
}

func TestJSONInputSatisfiesCheck(t *testing.T) {
	if _, err := Parse([]string{"github-stats", "--json-input-file", "x.json"}, nil); err != nil {
		t.Fatalf("Parse: %v", err)
	}
}

func TestUsage(t *testing.T) {
	var buf bytes.Buffer
	Usage(&buf, "github-stats")
	out := buf.String()
	for _, want := range []string{
		"Usage: github-stats [options]",
		"--access-token access_token",
		"--exclude-private",
		"--max-retries max_retries",
		"--dump-language-radar-template dump_language_radar_template",
		"--combined-output-file combined_output_file",
		"--dump-combined-template dump_combined_template",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("usage missing %q\n%s", want, out)
		}
	}
}

func TestIsSet(t *testing.T) {
	args, err := Parse([]string{"github-stats", "--json-input-file", ""}, nil)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if !args.IsSet("json-input-file") {
		t.Error("json-input-file should be set")
	}
	if args.IsSet("access-token") {
		t.Error("access-token should not be set")
	}
}
