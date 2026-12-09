# TODO : portage Zig → Go

Référence : `docs/specs/go-rewrite.md`, `tasks/plan.md`.

## Phase 1 — Fondations
- [x] T1 : `go.mod` + arborescence + templates embarqués
  - Acceptance : `go build ./...` compile, `//go:embed` expose les 4 SVG.
  - Verify : `go build ./...` ; `./github-stats --dump-overview-template -` (après T4).
  - Files : `go.mod`, `main.go`, `internal/assets/`, templates.
- [x] T2 : paquet `glob`
  - Acceptance : tous les cas de `glob.zig` passent, `*` traverse `/`, insensible casse.
  - Verify : `go test ./internal/glob`.
  - Files : `internal/glob/glob.go`, `glob_test.go`.
- [x] T3 : moteur de templates
  - Acceptance : `{{ champ }}` partout, milliers, champ inconnu = erreur, `{{` non fermé littéral.
  - Verify : `go test ./internal/template`.
  - Files : `internal/template/fill.go`, `fill_test.go`.
- [x] T4 : CLI/env
  - Acceptance : toutes les options, env insensible casse/`-`≡`_`, CLI > env > défaut, `--help`, `--version`, erreurs/exit codes.
  - Verify : `go test ./internal/cli`.
  - Files : `internal/cli/cli.go`, `cli_test.go`.

## Checkpoint 1
- [x] `gofmt -l .` vide, `go vet ./...`, `go test ./...`.

## Phase 2 — Données
- [x] T5 : types JSON + I/O
  - Acceptance : schéma exact, indentation 2, HTML non échappé, inconnus ignorés, `null` langages/couleur.
  - Verify : test aller-retour fixture.
  - Files : `internal/stats/types.go`, `json_test.go`, `testdata/`.
- [x] T6 : client HTTP
  - Acceptance : Bearer, `X-GitHub-Api-Version: 2026-03-10`, GraphQL/REST, retry.
  - Verify : `httptest`.
  - Files : `internal/httpclient/`.
- [x] T7 : collecte
  - Acceptance : viewer/emails/années, subdivision à 100, déduplication, views, tri.
  - Verify : faux serveur + fixtures.
  - Files : `internal/stats/collect.go`, tests.
- [x] T8 : `lines_changed`
  - Acceptance : file par timestamp, retries 202/403/429 + délai 0–4 s, repli git exact.
  - Verify : tests unitaires + fixture git locale.
  - Files : `internal/stats/lines.go`, `internal/gitcli/`.

## Checkpoint 2
- [x] Collecte testée de bout en bout contre `httptest`.

## Phase 3 — Rendu
- [x] T9 : agrégation
  - Acceptance : exclusions glob/privés, sommes, langages triés, total.
  - Verify : tests unitaires.
  - Files : `internal/stats/aggregate.go`.
- [x] T10 : `overview` + `languages`
  - Acceptance : placeholders et sortie conformes.
  - Verify : golden/structure.
  - Files : `internal/render/overview.go`, `languages.go`.
- [x] T11 : `contributions` + `languageRadar`
  - Acceptance : géométrie, `min_frac = 0.08`, 6 axes, légende, % réels.
  - Verify : golden/structure + échantillonnage de coordonnées.
  - Files : `internal/render/contributions.go`, `radar.go`.

## Checkpoint 3
- [x] Fixture JSON → 4 SVG produits, relus.

## Phase 4 — Intégration / CI
- [x] T12 : câblage `main`
  - Acceptance : dumps, JSON in/out, API, rendus, `-` stdin/stdout.
  - Verify : E2E fixture.
  - Files : `main.go`.
- [x] T13 : build/release/CI
  - Acceptance : `make release`, workflows Go, artefacts nommés.
  - Verify : build local 2–3 cibles + lint workflow.
  - Files : `Makefile`, `.github/workflows/*.yml`.
- [x] T14 : nettoyage
  - Acceptance : `.gitignore`/`.gitattributes` à jour, Zig retiré (si validé), README exact.
  - Verify : `git grep -i zig` (hors docs) ; build/test.
  - Files : `.gitignore`, `.gitattributes`, `README.md`, suppression `src/*.zig`, `build.zig*`.

## Checkpoint 4
- [x] `make release` OK, CI cohérente.

## Phase 5 — Validation
- [x] T15 : `gofmt`, `go vet`, `go test ./...`, E2E.
- [ ] T16 : relectures bugs / cas limites / sécurité.
- [ ] T17 : test manuel + validation humaine.
- [ ] T18 : PR vers `dev`.
