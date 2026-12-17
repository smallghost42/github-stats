# GitHub Stats

Generate theme-aware SVG stats cards for your GitHub profile with GitHub Actions. A Go rewrite of [`jstrieb/github-stats`](https://github.com/jstrieb/github-stats).

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="assets/preview-dark.png">
  <img src="assets/preview-light.png" alt="GitHub Stats combined card preview" width="100%">
</picture>

## Quick start

1. Create a **classic** token with the `read:user`, `user:email`, and `repo` scopes: [token settings](https://github.com/settings/tokens).
2. Fork this repository.
3. Add `ACCESS_TOKEN` as an Actions secret under **Settings → Secrets and variables → Actions**.
4. Run the **Generate Stats Images** workflow from the **Actions** tab. It also runs daily.
5. Add the card to your profile README:

```html
<div align="center">
  <img src="https://github.com/[USERNAME]/github-stats/blob/generated/combined.svg#gh-dark-mode-only" alt="Contributions and language breakdown" width="100%" />
  <img src="https://github.com/[USERNAME]/github-stats/blob/generated/combined.svg#gh-light-mode-only" alt="Contributions and language breakdown" width="100%" />
</div>
```

Replace `[USERNAME]` with your GitHub username.

Generated files live on the `generated` branch:

| File | Contents |
| --- | --- |
| `combined.svg` | Contributions and languages in one wide card with a soft aura, fading dot grid, and banner. |
| `contributions.svg` | Contribution total split into commits, pull requests, issues, and reviews, plus stars, forks, followers, repositories, lines changed, and views. |
| `language-radar.svg` | Top five languages plus `Other`, with true byte shares. C and C++ are combined into `C/C++`. |

All cards are transparent and switch between light and dark themes via `#gh-dark-mode-only` / `#gh-light-mode-only`.

## Configuration

| Variable | Required | Purpose |
| --- | --- | --- |
| `ACCESS_TOKEN` | Yes | Classic token with `read:user`, `user:email`, and `repo`. |
| `EXCLUDE_REPOS` | No | Comma-separated repository globs to skip. |
| `EXCLUDE_LANGS` | No | Comma-separated languages to skip (case-insensitive). |
| `EXCLUDE_PRIVATE` | No | Set to `true` to skip private repositories. |

Excluding the stats repository itself keeps it out of your totals.

## CLI

```bash
go build -o github-stats .
./github-stats --access-token "$GITHUB_TOKEN" --json-output-file stats.json
./github-stats --json-input-file stats.json --silent
```

The second command renders the cards from JSON without calling the API. Useful output flags: `--contributions-output-file`, `--language-radar-output-file`, and `--combined-output-file`. Release binaries are built from tags by the release workflow.

## Notes

- Line counts can be over- or under-estimated; GitHub may include generated files or skip very large repositories.
- View counts can be incomplete, especially for repositories you do not own.
- Only repositories with commit contributions are counted.
- Private repository data requires a token with the `repo` scope.

## License and credits

GNU General Public License v3.0. See [LICENSE](LICENSE).

A Go rewrite inspired by [`jstrieb/github-stats`](https://github.com/jstrieb/github-stats) by **Jacob Strieb**, and by [`anuraghazra/github-readme-stats`](https://github.com/anuraghazra/github-readme-stats). Uses [GitHub Octicons](https://primer.style/octicons/).
