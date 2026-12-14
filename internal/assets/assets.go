package assets

import _ "embed"

//go:embed templates/overview.svg
var OverviewTemplate string

//go:embed templates/languages.svg
var LanguagesTemplate string

//go:embed templates/contributions.svg
var ContributionsTemplate string

//go:embed templates/language_radar.svg
var LanguageRadarTemplate string

//go:embed templates/combined.svg
var CombinedTemplate string
