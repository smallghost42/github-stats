package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"strings"

	"github.com/smallghost42/github-stats/internal/assets"
	"github.com/smallghost42/github-stats/internal/cli"
	"github.com/smallghost42/github-stats/internal/httpclient"
	"github.com/smallghost42/github-stats/internal/logging"
	"github.com/smallghost42/github-stats/internal/render"
	"github.com/smallghost42/github-stats/internal/stats"
)

var version = "2.0.1"

func main() {
	os.Exit(run(os.Args, os.Environ()))
}

func run(argv, environ []string) int {
	args, err := cli.Parse(argv, environ)
	if err != nil {
		if errors.Is(err, cli.ErrHelp) {
			cli.Usage(os.Stdout, argv[0])
			return 0
		}
		fmt.Fprintln(os.Stderr, err)
		cli.Usage(os.Stdout, argv[0])
		return 1
	}

	logger := logging.New(os.Stderr, logLevel(args))

	if args.Version {
		fmt.Printf("GitHub Stats version %s\nhttps://github.com/jstrieb/github-stats\nCreated by Jacob Strieb\n", version)
		return 0
	}

	if args.IsSet("dump-overview-template") {
		return dump(logger, assets.OverviewTemplate, args.DumpOverviewTemplate)
	}
	if args.IsSet("dump-languages-template") {
		return dump(logger, assets.LanguagesTemplate, args.DumpLanguagesTemplate)
	}
	if args.IsSet("dump-contributions-template") {
		return dump(logger, assets.ContributionsTemplate, args.DumpContributionsTemplate)
	}
	if args.IsSet("dump-language-radar-template") {
		return dump(logger, assets.LanguageRadarTemplate, args.DumpLanguageRadarTemplate)
	}
	if args.IsSet("dump-combined-template") {
		return dump(logger, assets.CombinedTemplate, args.DumpCombinedTemplate)
	}

	excludeRepos := splitList(args.ExcludeRepos, " ,\t\r\n|\"'")
	excludeLangs := splitList(args.ExcludeLangs, ",\t\r\n|\"'")
	if !args.IsSet("exclude-repos") {
		excludeRepos = nil
	}
	if !args.IsSet("exclude-langs") {
		excludeLangs = nil
	}

	ctx := context.Background()
	var statistics stats.Statistics
	if args.IsSet("json-input-file") {
		data, err := readFile(logger, args.JSONInputFile)
		if err != nil {
			return fail(err)
		}
		statistics, err = initFromJSON(data)
		if err != nil {
			return fail(err)
		}
	} else {
		logger.Info("Collecting statistics from GitHub API")
		client := httpclient.New(args.AccessToken)
		collector := stats.NewCollector(client, logger, args.MaxRetries)
		statistics, err = collector.Collect(ctx)
		if err != nil {
			return fail(err)
		}
	}

	if args.IsSet("json-output-file") {
		data, err := marshalJSON(statistics)
		if err != nil {
			return fail(err)
		}
		if err := writeFile(logger, args.JSONOutputFile, data); err != nil {
			return fail(err)
		}
	}

	agg := stats.AggregateStats(&statistics, excludeRepos, excludeLangs, args.ExcludePrivate)

	overviewTemplate, err := loadTemplate(logger, args, "overview-template", assets.OverviewTemplate)
	if err != nil {
		return fail(err)
	}
	languagesTemplate, err := loadTemplate(logger, args, "languages-template", assets.LanguagesTemplate)
	if err != nil {
		return fail(err)
	}
	contributionsTemplate, err := loadTemplate(logger, args, "contributions-template", assets.ContributionsTemplate)
	if err != nil {
		return fail(err)
	}
	languageRadarTemplate, err := loadTemplate(logger, args, "language-radar-template", assets.LanguageRadarTemplate)
	if err != nil {
		return fail(err)
	}
	combinedTemplate, err := loadTemplate(logger, args, "combined-template", assets.CombinedTemplate)
	if err != nil {
		return fail(err)
	}

	overview, err := render.Overview(agg, overviewTemplate)
	if err != nil {
		return fail(err)
	}
	languages, err := render.Languages(agg, languagesTemplate)
	if err != nil {
		return fail(err)
	}
	contributions, err := render.Contributions(agg, contributionsTemplate)
	if err != nil {
		return fail(err)
	}
	languageRadar, err := render.LanguageRadar(agg, languageRadarTemplate)
	if err != nil {
		return fail(err)
	}
	combined, err := render.Combined(agg, combinedTemplate)
	if err != nil {
		return fail(err)
	}

	outputs := []struct {
		flag     string
		value    string
		fallback string
		data     string
	}{
		{"overview-output-file", args.OverviewOutputFile, "overview.svg", overview},
		{"languages-output-file", args.LanguagesOutputFile, "languages.svg", languages},
		{"contributions-output-file", args.ContributionsOutputFile, "contributions.svg", contributions},
		{"language-radar-output-file", args.LanguageRadarOutputFile, "language-radar.svg", languageRadar},
		{"combined-output-file", args.CombinedOutputFile, "combined.svg", combined},
	}
	for _, output := range outputs {
		path := output.fallback
		if args.IsSet(output.flag) {
			path = output.value
		}
		if err := writeFile(logger, path, []byte(output.data)); err != nil {
			return fail(err)
		}
	}
	return 0
}

func fail(err error) int {
	fmt.Fprintf(os.Stderr, "error: %v\n", err)
	return 1
}

func logLevel(args *cli.Args) slog.Level {
	switch {
	case args.Silent:
		return slog.LevelError
	case args.Debug:
		return slog.LevelDebug
	case args.Verbose:
		return slog.LevelInfo
	default:
		return slog.LevelWarn
	}
}

func initFromJSON(data []byte) (stats.Statistics, error) {
	var statistics stats.Statistics
	if err := json.Unmarshal(data, &statistics); err != nil {
		return stats.Statistics{}, err
	}
	if err := validateRequired(data); err != nil {
		return stats.Statistics{}, err
	}
	return statistics, nil
}

// validateRequired mirrors the original parser, which rejects documents that
// omit non-optional fields but ignores unknown ones.
func validateRequired(data []byte) error {
	var top map[string]json.RawMessage
	if err := json.Unmarshal(data, &top); err != nil {
		return err
	}
	for _, key := range []string{"repositories", "user", "name", "emails"} {
		raw, ok := top[key]
		if !ok {
			return fmt.Errorf("missing field `%s`", key)
		}
		if isNull(raw) {
			return fmt.Errorf("invalid null value for field `%s`", key)
		}
	}

	var repositories []map[string]json.RawMessage
	if err := json.Unmarshal(top["repositories"], &repositories); err != nil {
		return err
	}
	for i, repository := range repositories {
		for _, key := range []string{"name", "stars", "forks", "languages", "lines_changed", "views", "private"} {
			raw, ok := repository[key]
			if !ok {
				return fmt.Errorf("repositories[%d]: missing field `%s`", i, key)
			}
			if key != "languages" && isNull(raw) {
				return fmt.Errorf("repositories[%d]: invalid null value for field `%s`", i, key)
			}
		}
		if isNull(repository["languages"]) {
			continue
		}
		var languages []map[string]json.RawMessage
		if err := json.Unmarshal(repository["languages"], &languages); err != nil {
			return err
		}
		for j, language := range languages {
			for _, key := range []string{"name", "size"} {
				raw, ok := language[key]
				if !ok {
					return fmt.Errorf("repositories[%d].languages[%d]: missing field `%s`", i, j, key)
				}
				if isNull(raw) {
					return fmt.Errorf("repositories[%d].languages[%d]: invalid null value for field `%s`", i, j, key)
				}
			}
		}
	}
	return nil
}

func isNull(raw json.RawMessage) bool {
	return string(bytes.TrimSpace(raw)) == "null"
}

func marshalJSON(statistics stats.Statistics) ([]byte, error) {
	var buffer bytes.Buffer
	encoder := json.NewEncoder(&buffer)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(statistics); err != nil {
		return nil, err
	}
	return bytes.TrimSuffix(buffer.Bytes(), []byte("\n")), nil
}

func dump(logger *slog.Logger, content string, path string) int {
	if err := writeFile(logger, path, []byte(content)); err != nil {
		return fail(err)
	}
	return 0
}

func loadTemplate(logger *slog.Logger, args *cli.Args, flag string, embedded string) (string, error) {
	if !args.IsSet(flag) {
		return embedded, nil
	}
	var path string
	switch flag {
	case "overview-template":
		path = args.OverviewTemplate
	case "languages-template":
		path = args.LanguagesTemplate
	case "contributions-template":
		path = args.ContributionsTemplate
	case "language-radar-template":
		path = args.LanguageRadarTemplate
	case "combined-template":
		path = args.CombinedTemplate
	}
	data, err := readFile(logger, path)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func readFile(logger *slog.Logger, path string) ([]byte, error) {
	logger.Info("Reading data", "path", path)
	if path == "-" {
		return io.ReadAll(os.Stdin)
	}
	return os.ReadFile(path)
}

func writeFile(logger *slog.Logger, path string, data []byte) error {
	logger.Info("Writing data", "path", path)
	if path == "-" {
		_, err := os.Stdout.Write(data)
		return err
	}
	return os.WriteFile(path, data, 0o666)
}

func splitList(original, separators string) []string {
	if original == "" {
		return []string{}
	}
	tokens := strings.FieldsFunc(original, func(r rune) bool {
		return strings.ContainsRune(separators, r)
	})
	for i := range tokens {
		tokens[i] = strings.Trim(tokens[i], " ")
	}
	return tokens
}
