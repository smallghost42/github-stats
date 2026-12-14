package cli

import (
	"errors"
	"fmt"
	"io"
	"reflect"
	"strconv"
	"strings"
	"sync"
)

// ErrHelp is returned when -h or --help is requested.
var ErrHelp = errors.New("help requested")

// Args mirrors the original Zig argument struct. Struct order controls the
// order of the usage text.
type Args struct {
	AccessToken               string `cli:"access-token"`
	JSONInputFile             string `cli:"json-input-file"`
	JSONOutputFile            string `cli:"json-output-file"`
	Silent                    bool   `cli:"silent"`
	Debug                     bool   `cli:"debug"`
	Verbose                   bool   `cli:"verbose"`
	ExcludeRepos              string `cli:"exclude-repos"`
	ExcludeLangs              string `cli:"exclude-langs"`
	ExcludePrivate            bool   `cli:"exclude-private"`
	OverviewOutputFile        string `cli:"overview-output-file"`
	LanguagesOutputFile       string `cli:"languages-output-file"`
	ContributionsOutputFile   string `cli:"contributions-output-file"`
	LanguageRadarOutputFile   string `cli:"language-radar-output-file"`
	CombinedOutputFile        string `cli:"combined-output-file"`
	OverviewTemplate          string `cli:"overview-template"`
	LanguagesTemplate         string `cli:"languages-template"`
	ContributionsTemplate     string `cli:"contributions-template"`
	LanguageRadarTemplate     string `cli:"language-radar-template"`
	CombinedTemplate          string `cli:"combined-template"`
	MaxRetries                uint64 `cli:"max-retries" default:"25"`
	Version                   bool   `cli:"version"`
	DumpOverviewTemplate      string `cli:"dump-overview-template"`
	DumpLanguagesTemplate     string `cli:"dump-languages-template"`
	DumpContributionsTemplate string `cli:"dump-contributions-template"`
	DumpLanguageRadarTemplate string `cli:"dump-language-radar-template"`
	DumpCombinedTemplate      string `cli:"dump-combined-template"`

	seen map[string]bool
}

// IsSet reports whether the option was provided on the command line or in the
// environment. Defaults don't count.
func (a *Args) IsSet(name string) bool {
	return a.seen[normalize(name)]
}

// Usage writes the option list to w.
func Usage(w io.Writer, argv0 string) {
	fmt.Fprintf(w, "Usage: %s [options]\n\nOptions:\n", argv0)
	for _, spec := range specs() {
		if spec.isBool {
			fmt.Fprintf(w, "--%s\n", spec.tag)
		} else {
			fmt.Fprintf(w, "--%s %s\n", spec.tag, strings.ReplaceAll(spec.tag, "-", "_"))
		}
	}
}

// Parse applies CLI arguments, then environment variables, then defaults.
func Parse(argv []string, environ []string) (*Args, error) {
	a := &Args{seen: make(map[string]bool)}
	lookup := specLookup()

	for i := 1; i < len(argv); i++ {
		raw := argv[i]
		if raw == "-h" || raw == "--help" {
			return nil, ErrHelp
		}
		if !strings.HasPrefix(raw, "--") {
			return nil, fmt.Errorf("Unknown argument: '%s'", raw)
		}
		key := normalize(raw[2:])
		spec, ok := lookup[key]
		if !ok || a.seen[key] {
			return nil, fmt.Errorf("Unknown argument: '%s'", raw)
		}
		if spec.isBool {
			if err := a.setBool(spec, true); err != nil {
				return nil, err
			}
			a.seen[key] = true
			continue
		}
		i++
		if i >= len(argv) {
			return nil, fmt.Errorf("Missing required value for argument %s %s", raw, strings.ReplaceAll(spec.tag, "-", "_"))
		}
		if err := a.setString(spec, argv[i]); err != nil {
			return nil, err
		}
		a.seen[key] = true
	}

	for _, entry := range environ {
		name, value, ok := strings.Cut(entry, "=")
		if !ok {
			continue
		}
		key := normalize(name)
		spec, ok := lookup[key]
		if !ok || a.seen[key] {
			continue
		}
		if spec.isBool {
			if err := a.setBool(spec, value != "" && !strings.EqualFold(value, "false")); err != nil {
				return nil, err
			}
		} else if err := a.setString(spec, value); err != nil {
			return nil, err
		}
		a.seen[key] = true
	}

	for _, spec := range specs() {
		if a.seen[spec.key] || !spec.hasDefault {
			continue
		}
		if spec.isBool {
			if err := a.setBool(spec, spec.defaultValue == "true"); err != nil {
				return nil, err
			}
		} else if err := a.setString(spec, spec.defaultValue); err != nil {
			return nil, err
		}
		a.seen[spec.key] = true
	}

	if !a.Version && a.AccessToken == "" && !a.IsSet("json-input-file") {
		return nil, errors.New("You must pass an input file or a GitHub token.")
	}
	return a, nil
}

type fieldSpec struct {
	tag          string
	key          string
	index        int
	isBool       bool
	isString     bool
	hasDefault   bool
	defaultValue string
}

var (
	specsOnce   sync.Once
	builtSpecs  []fieldSpec
	builtLookup map[string]fieldSpec
)

func specs() []fieldSpec {
	specsOnce.Do(buildSpecs)
	return builtSpecs
}

func specLookup() map[string]fieldSpec {
	specsOnce.Do(buildSpecs)
	return builtLookup
}

func buildSpecs() {
	typ := reflect.TypeOf(Args{})
	out := make([]fieldSpec, 0, typ.NumField())
	lookup := make(map[string]fieldSpec, typ.NumField())
	for i := 0; i < typ.NumField(); i++ {
		field := typ.Field(i)
		tag := field.Tag.Get("cli")
		if tag == "" {
			continue
		}
		spec := fieldSpec{
			tag:        tag,
			key:        normalize(tag),
			index:      i,
			isBool:     field.Type.Kind() == reflect.Bool,
			isString:   field.Type.Kind() == reflect.String,
			hasDefault: field.Tag.Get("default") != "",
		}
		spec.defaultValue = field.Tag.Get("default")
		out = append(out, spec)
		lookup[spec.key] = spec
	}
	builtSpecs = out
	builtLookup = lookup
}

func normalize(s string) string {
	return strings.ToLower(strings.ReplaceAll(s, "-", "_"))
}

func (a *Args) setBool(spec fieldSpec, v bool) error {
	field := reflect.ValueOf(a).Elem().Field(spec.index)
	field.SetBool(v)
	return nil
}

func (a *Args) setString(spec fieldSpec, raw string) error {
	field := reflect.ValueOf(a).Elem().Field(spec.index)
	switch {
	case spec.isString:
		field.SetString(raw)
	case field.Kind() == reflect.Uint64:
		n, err := strconv.ParseUint(raw, 0, 64)
		if err != nil {
			return fmt.Errorf("invalid value for --%s: %q", spec.tag, raw)
		}
		field.SetUint(n)
	default:
		return fmt.Errorf("unsupported option type for --%s", spec.tag)
	}
	return nil
}
