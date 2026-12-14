# GitHub Stats

Generate theme-aware SVG statistics cards for your GitHub profile with GitHub Actions.

This project collects profile and repository data — including private repositories and repositories you contribute to but do not own — and renders five cards plus a JSON dump. It is a Go rewrite of the original [`jstrieb/github-stats`](https://github.com/jstrieb/github-stats) template.

## Cards

| File | Contents |
| --- | --- |
| `overview.svg` | Stars, forks, contributions, lines changed, views, and repositories. |
| `languages.svg` | Full language breakdown by bytes. |
| `contributions.svg` | All-time contribution total, split into commits, pull requests, issues, and reviews, with a footer for stars, forks, followers, repositories, lines changed, and views. |
| `language-radar.svg` | Top five languages plus `Other`, with true byte shares. C and C++ are combined into `C/C++`. |
| `combined.svg` | Contributions and languages side by side in one wide card. |

Every card has light and dark variants. The three line cards (`contributions.svg`, `language-radar.svg`, and `combined.svg`) have transparent backgrounds and export cleanly to PNG.

## Features

- Runs entirely in GitHub Actions; no server required.
- Includes private repositories through your own access token.
- Theme-aware output using GitHub's `#gh-dark-mode-only` and `#gh-light-mode-only` fragments.
- Minimal, borderless contribution and language cards, including a combined wide card.
- JSON output for custom analysis.
- Regenerates on a schedule and on demand.

## Installation

1. Create a **classic** personal access token with the `read:user`, `user:email`, and `repo` scopes: [GitHub token settings](https://github.com/settings/tokens).
2. Fork or copy this repository: [smallghost42/github-stats](https://github.com/smallghost42/github-stats/fork).
3. Add a repository secret named `ACCESS_TOKEN` with your token under **Settings → Secrets and variables → Actions**.
4. (Optional) Add `EXCLUDE_REPOS` and/or `EXCLUDE_LANGS` secrets.
   - Comma-separated. Glob patterns are supported, and language names are case-insensitive.
   - Excluding the stats repository itself keeps it out of your totals.
5. Run the **Generate Stats Images** workflow from the **Actions** tab.
6. Add the generated files to your profile README.

The workflow also runs every 24 hours. Generated files are committed to the `generated` branch.

### Profile layout

Use the combined card on its own:

```html
<div align="center">
  <img src="https://github.com/[USERNAME]/github-stats/blob/generated/combined.svg#gh-dark-mode-only" alt="Contributions and language breakdown" width="100%" />
  <img src="https://github.com/[USERNAME]/github-stats/blob/generated/combined.svg#gh-light-mode-only" alt="Contributions and language breakdown" width="100%" />
</div>
```

Or put the two line cards side by side:

```html
<div align="center">
  <img src="https://github.com/[USERNAME]/github-stats/blob/generated/contributions.svg#gh-dark-mode-only" alt="Contribution breakdown" width="49%" />
  <img src="https://github.com/[USERNAME]/github-stats/blob/generated/language-radar.svg#gh-dark-mode-only" alt="Language breakdown" width="49%" />
  <img src="https://github.com/[USERNAME]/github-stats/blob/generated/contributions.svg#gh-light-mode-only" alt="Contribution breakdown" width="49%" />
  <img src="https://github.com/[USERNAME]/github-stats/blob/generated/language-radar.svg#gh-light-mode-only" alt="Language breakdown" width="49%" />
</div>
```

Replace `[USERNAME]` with your GitHub username. The other cards (`overview.svg` and `languages.svg`) can be added the same way.

### Transparent PNG

```bash
rsvg-convert -w 880 -h 440 --keep-aspect-ratio contributions.svg -o contributions.png
rsvg-convert -w 880 -h 440 --keep-aspect-ratio language-radar.svg -o language-radar.png
rsvg-convert -w 1520 -h 440 --keep-aspect-ratio combined.svg -o combined.png
```

## Configuration

| Variable | Required | Purpose |
| --- | --- | --- |
| `ACCESS_TOKEN` | Yes | Classic token with `read:user`, `user:email`, and `repo`. |
| `EXCLUDE_REPOS` | No | Comma-separated repository globs to skip. |
| `EXCLUDE_LANGS` | No | Comma-separated languages to skip (case-insensitive). |
| `EXCLUDE_PRIVATE` | No | Set to `true` to skip private repositories. |

The workflow also accepts CLI flags; edit [the workflow](.github/workflows/main.yml) to change them.

## CLI

Build the binary:

```bash
go build -o github-stats .
./github-stats --help
```

Collect stats and write JSON:

```bash
./github-stats --access-token "$GITHUB_TOKEN" --json-output-file stats.json
```

Render the cards from JSON without calling the API:

```bash
./github-stats --json-input-file stats.json --silent
```

Useful output flags: `--overview-output-file`, `--languages-output-file`, `--contributions-output-file`, `--language-radar-output-file`, and `--combined-output-file`.

Release binaries are built from tags by the release workflow.

## Analyzing the data

The JSON file contains one entry per repository, including languages, stars, forks, views, and lines changed.

List repositories by views:

```bash
jq '.repositories | sort_by(.views) | del(.[].languages)' stats.json
```

List languages by total bytes:

```bash
jq --raw-output '
  [.repositories[].languages[]]
    | group_by(.name)
    | sort_by([.[].size] | add)
    | .[]
    | "\(.[0].name): \([.[].size] | add)"
' stats.json
```

## Notes

- Line counts can be over- or under-estimated; GitHub may include generated files or skip very large repositories.
- View counts can be incomplete, especially for repositories you do not own.
- Only repositories with commit contributions are counted.
- Private repository data requires a token with the `repo` scope.

## License

GNU General Public License v3.0. See [LICENSE](LICENSE).

## Credits

This project is a Go rewrite inspired by [`jstrieb/github-stats`](https://github.com/jstrieb/github-stats), originally created by **Jacob Strieb**. The original template and design are his work; credit for the original project belongs to him.

It was also inspired by [`anuraghazra/github-readme-stats`](https://github.com/anuraghazra/github-readme-stats) and uses [GitHub Octicons](https://primer.style/octicons/).
