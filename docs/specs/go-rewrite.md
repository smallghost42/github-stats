# Spec : portage de github-stats de Zig vers Go

- **Branche :** `feat/go-rewrite` (depuis `dev`)
- **Statut :** en attente de validation humaine

## Objectif

Remplacer l'implémentation Zig par une implémentation Go équivalente qui préserve
le contrat observable du programme :

1. mêmes options CLI et variables d'environnement, même précédence ;
2. même schéma JSON en entrée et en sortie ;
3. mêmes quatre fichiers SVG générés à partir des mêmes templates ;
4. mêmes appels GitHub (GraphQL + REST), même logique d'agrégation, de retry et
   de repli sur `git` ;
5. mêmes artefacts de release pour les cibles supportées par Go.

Motivation : demande explicite de l'utilisateur. Hors périmètre : nouvelles
fonctionnalités, refonte visuelle, changement du contrat public.

## Stack

- Go (installé : `go1.27.4` ; directive `go 1.24` dans `go.mod`).
- **Bibliothèque standard uniquement** : `net/http`, `encoding/json`, `os/exec`,
  `container/heap`, `embed`. Aucune dépendance tierce.
- Cross-compilation avec `CGO_ENABLED=0`.

## Contrat de compatibilité

### Options CLI (noms exacts, `--long` uniquement)

| Option | Type | Défaut |
|---|---|---|
| `--access-token` | string | – |
| `--json-input-file` | string | – |
| `--json-output-file` | string | – |
| `--silent` | bool | false |
| `--debug` | bool | false |
| `--verbose` | bool | false |
| `--exclude-repos` | string | – |
| `--exclude-langs` | string | – |
| `--exclude-private` | bool | false |
| `--overview-output-file` | string | `overview.svg` |
| `--languages-output-file` | string | `languages.svg` |
| `--contributions-output-file` | string | `contributions.svg` |
| `--language-radar-output-file` | string | `language-radar.svg` |
| `--overview-template` | string | template embarqué |
| `--languages-template` | string | template embarqué |
| `--contributions-template` | string | template embarqué |
| `--language-radar-template` | string | template embarqué |
| `--max-retries` | int (base 0) | 25 |
| `--version` | bool | false |
| `--dump-overview-template` | string | – |
| `--dump-languages-template` | string | – |
| `--dump-contributions-template` | string | – |
| `--dump-language-radar-template` | string | – |

Comportements à conserver :

- `-h` / `--help` : affiche l'usage et sort 0.
- Argument inconnu ou valeur manquante : message sur stderr, usage, sortie 1.
- Variables d'environnement : même nom que l'option, insensible à la casse,
  `-` ≡ `_` (ex. `ACCESS_TOKEN`, `MAX_RETRIES`).
- Précédence : CLI > environnement > défaut.
- Booléen d'environnement : vrai si non vide et différent de `false`
  (insensible à la casse).
- Si ni `--access-token` ni `--json-input-file` (hors `--version`) : erreur
  « You must pass an input file or a GitHub token. » + usage, sortie 1.
- `--version` affiche :
  `GitHub Stats version <version> (<commit 8 car.>)` puis l'URL et l'auteur.
- `-` en entrée/sortie de fichier signifie stdin/stdout.

### Schéma JSON (identique, snake_case)

```json
{
  "repositories": [
    {
      "name": "owner/repo",
      "stars": 0,
      "forks": 0,
      "languages": [{"name": "Go", "size": 123, "color": "#00ADD8"}],
      "lines_changed": 0,
      "views": 0,
      "private": false
    }
  ],
  "user": "login",
  "name": "Display Name",
  "emails": ["a@b.c"],
  "repo_contributions": 0,
  "issue_contributions": 0,
  "commit_contributions": 0,
  "pr_contributions": 0,
  "review_contributions": 0,
  "followers": 0
}
```

- Sortie : indentation 2 espaces, échappement HTML désactivé (`SetEscapeHTML(false)`).
- Entrée : champs inconnus ignorés.
- `languages` et `color` sont nullables (`null` accepté).

### Templates et rendu

- Placeholders `{{ champ }}` (espaces autour du nom tolérés), remplacés partout.
- Champ entier : formaté avec séparateur de milliers (virgule).
- Champ chaîne : inséré tel quel.
- Champ inconnu : erreur.
- `{{` sans `}}` : traité littéralement.
- Vue d'ensemble : champs de l'agrégat (`name`, `stars`, `forks`,
  `lines_changed`, `views`, `repos`, `contributions`, `followers`, `languages_total`).
- Langages : `lang_list` et `progress` (comme aujourd'hui).
- Contributions et radar des langages : `radar_body`.
- Géométrie et sortie SVG identiques aux fonctions actuelles
  (`contributions`, `languageRadar`), y compris le plancher `min_frac = 0.08`
  et le recadrage du polygone sur la plus grande valeur.

### Logique de données

- GraphQL `viewer` : `login`, `name`, `followers.totalCount`,
  `contributionsCollection.contributionYears`.
- REST `GET /user/emails` ; repli `{login}@users.noreply.github.com`.
- Par année, `contributionsCollection(from,to)` avec les 5 totaux et
  `commitContributionsByRepository(maxRepositories: 100)`.
- Si 100 dépôts renvoyés : subdivision récursive par 2 puis 3 (12 → 6 → 3),
  sinon avertissement.
- Déduplication des dépôts par `nameWithOwner` entre années.
- `GET /repos/{name}/traffic/views` pour `views`.
- `GET /repos/{name}/stats/contributors` pour `lines_changed` (somme `a + d`
  pour l'utilisateur connecté).
- Statuts 202/403/429 : remise en file avec délai aléatoire 0–4 s, jusqu'à
  `max_retries`, puis repli sur clone local :
  `git clone --bare --filter=blob:limit=1m --no-tags --single-branch`,
  `git -C <dir> log --numstat --pretty=tformat: --author <email>...`.
- Tri final des dépôts : `views` décroissant, puis `stars + forks` décroissant.
- En-tête `X-GitHub-Api-Version: 2026-03-10`, auth `Bearer <token>`.

### Agrégation

- Exclusions `--exclude-repos` / `--exclude-langs` par glob insensible à la
  casse, `*` seul joker, `*` traverse `/`.
- `--exclude-private` retire les dépôts privés.
- Somme de `stars`, `forks`, `lines_changed`, `views`, nombre de dépôts.
- Langages : somme des tailles par nom, couleur = dernière rencontrée,
  total = somme de toutes les tailles non exclues, tri par taille décroissante.

## Structure Go proposée

```
main.go                      point d'entrée (argparse + orchestration)
internal/cli/cli.go          parsing CLI/env, usage, précédence
internal/glob/glob.go        glob + tests portés depuis glob.zig
internal/template/fill.go    moteur de templates
internal/httpclient/…        cliente HTTP, retry, GraphQL/REST
internal/stats/…             types JSON, collecte, agrégation
internal/gitcli/git.go       repli git
internal/render/…            overview, languages, contributions, radar
internal/assets/templates/   templates SVG embarqués (go:embed)
testdata/                    fixtures JSON
```

## Commandes

```bash
go build -o github-stats .
go test ./...
go vet ./...
gofmt -l .
make release                 # matrice de cross-compilation
```

## Style

Go idiomatique : paquets petits, erreurs explicites remontées, `context` pour
les appels HTTP, pas de dépendances globales hormis `version` et le logger.

## Stratégie de test

- Unitaires : glob (cas de `glob.zig`), templates, parsing CLI/précédence,
  agrégation, géométrie des radars, aller-retour JSON.
- Intégration : serveur `httptest` simulant GraphQL/REST, fixture JSON →
  rendu des 4 SVG.
- Compatibilité : si un binaire Zig 0.16 est disponible, diff octet par octet
  des sorties ; sinon goldens relus manuellement et tests structurels.
- E2E : `./github-stats --json-input-file testdata/stats.json` produit les
  4 fichiers attendus.

## Limites (Always / Ask first / Never)

- **Always** : `gofmt`, `go vet`, `go test`, aucun secret dans les logs.
- **Ask first** : modifier le contrat CLI/JSON, ajouter une dépendance,
  réduire la matrice de release, supprimer les sources Zig.
- **Never** : committer des secrets, toucher la branche `generated`, supprimer
  un test sans accord.

## Critères de succès

- [ ] `go build ./...`, `go vet ./...`, `go test ./...` passent.
- [ ] Mêmes options/env/précédence, même sortie `--version`, même schéma JSON.
- [ ] Pour une même fixture JSON, les 4 SVG sont produits (idéalement identiques
      au Zig, à défaut structurellement équivalents et relus).
- [ ] La CI construit et teste avec Go ; la release produit les binaires pour la
      matrice retenue.
- [ ] Les sources Zig sont retirées (si validé) et le README reste exact.

## Questions ouvertes (à valider)

1. **Fidélité** : sortie octet pour octet quand c'est possible, ou
   comportement équivalent ?
2. **Matrice de release** : Go ne couvre pas les ~60 cibles Zig
   (maccatalyst, hexagon, aarch64_be, etc.). Jeu courant retenu ?
3. **Sources Zig** : suppression complète ou conservation temporaire ?
4. **Cible de PR** : `dev` (intégration) ou `master` ?
