# Plan d'implémentation : portage Zig → Go

## Vue d'ensemble

Réécrire `github-stats` en Go (stdlib seule) en conservant le contrat décrit
dans `docs/specs/go-rewrite.md`, puis basculer la CI et la release sur Go et
supprimer les sources Zig.

## Décisions d'architecture

- **Stdlib uniquement** : `net/http` + `encoding/json` suffisent ; pas de
  dépendance CLI (parseur maison pour reproduire exactement les noms d'options
  et la précédence CLI/env).
- **Templates** : conserver les `.svg` tels quels et les embarquer avec
  `//go:embed` ; réimplémenter le mini-moteur `{{ champ }}` à l'identique
  (mise en forme des milliers, erreur sur champ inconnu).
- **Paquets par responsabilité** : `cli`, `glob`, `template`, `httpclient`,
  `stats`, `gitcli`, `render`, `assets`.
- **Compatibilité JSON** : structs Go avec tags `snake_case`, `omitempty`
  interdit (tous les champs sont toujours émis), `SetEscapeHTML(false)`.
- **Release** : matrice explicite `GOOS/GOARCH` supportée par Go, noms
  d'artefacts conservés pour les cibles communes ; `CGO_ENABLED=0`.
- **Version** : `-ldflags -X main.version=…`, suffixe court du commit si `git`
  est disponible.

## Graphe de dépendances

```
cli ─┐
glob ─┼─→ stats ─→ render ─→ main
template ─┘        ↑
httpclient ────────┤
gitcli ────────────┘
```

Ordre : glob/template/cli → httpclient/gitcli → stats → render → main → CI.

## Phases et tâches

### Phase 1 : fondations
1. Initialiser `go.mod`, l'arborescence, copier les templates dans
   `internal/assets/templates/` (+ `embed`).
2. Porter `glob` avec tous les cas de test Zig.
3. Porter le moteur de templates + tests (milliers, inconnu, `}}` manquant).
4. Parseur CLI/env + `--version`, `--help`, `-` stdin/stdout, dump de templates
   + tests de précédence.

**Checkpoint 1** : `go build`, `go test ./internal/...`, `go vet` passent.

### Phase 2 : données
5. Types JSON + lecture/écriture compatible + tests d'aller-retour.
6. Client HTTP (auth, version d'API, retry/keep-alive) + tests `httptest`.
7. Collecte GraphQL/REST : basic info, emails, par année, subdivision 100,
   déduplication, views.
8. Calcul `lines_changed` : file par timestamp, retries 202/403/429, repli
   `git clone` + `git log --numstat`.

**Checkpoint 2** : collecte testée contre un faux GitHub (`httptest`).

### Phase 3 : rendu
9. Agrégation (exclusions glob, privés, langages, tri).
10. `overview` + `languages` (placeholders et liste de langages).
11. `contributions` (radar losange, `min_frac`) et `languageRadar`
    (6 axes, légende, pourcentages réels).

**Checkpoint 3** : fixture JSON → 4 SVG, tests goldens/structurels.

### Phase 4 : intégration et CI
12. Câbler `main` (version, dumps, entrée JSON ou API, sortie JSON, 4 rendus).
13. `Makefile` + workflow `main.yml` (setup-go, `go build`, `go test`) +
    `release.yml` (matrice `GOOS/GOARCH`, noms d'artefacts).
14. Mettre à jour `.gitignore`/`.gitattributes`, retirer Zig, ajuster README si
    nécessaire.

**Checkpoint 4** : `make release` local pour 2–3 cibles, CI cohérente.

### Phase 5 : validation
15. E2E fixture, `gofmt`, `go vet`, `go test ./...`.
16. Relectures bugs / cas limites / sécurité, test manuel, validation humaine,
    PR vers `dev`.

## Risques et mitigations

| Risque | Impact | Mitigation |
|---|---|---|
| Go ne couvre pas toutes les cibles Zig | Moyen | Matrice réduite validée ; documenter la perte |
| Écart d'arrondi `%.Nf` vs `{d:.N}` | Faible | Diff avec binaire Zig si obtainable, sinon tests goldens |
| Échappement JSON différent (`<`, `>`, `&`) | Faible | `SetEscapeHTML(false)` + test |
| Comportement HTTP/keep-alive | Faible | `net/http` gère keep-alive ; retry explicite conservé |
| Régression de la logique 100 dépôts | Moyen | Tests dédiés à la subdivision |
| Perte du suivi upstream (fork) | Élevé (produit) | Décision humaine explicite avant merge |

## Questions ouvertes

Voir `docs/specs/go-rewrite.md` (fidélité, matrice, sources Zig, cible PR).
