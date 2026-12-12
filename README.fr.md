# laravel-go-cockpit

Portage **expérimental** d'un cockpit de productivité personnel (une interface web sur un « second brain » Markdown
versionné dans git) vers [Laravel for Go](https://github.com/laravel/go) v0.2 (`go.laravel.com`, bêta), avec Inertia v3 + React + TypeScript + Tailwind v4.

Il a été écrit pour comparer des frameworks sur une vraie application, non triviale : la même application a été
portée, fonction pour fonction, vers Laravel for Go, Laravel for Rust, Phoenix LiveView et Loco. L'application d'origine reste en TypeScript.

> ⚠️ **Non maintenu. Aucune garantie. Pas fait pour la production en l'état.** Publié comme référence pour la
> comparaison. Les issues et PR ne seront probablement pas traitées.

English version: [README.md](README.md).

## Fonctions

- **Todos** lues dans les `Roadmap.md` d'un « second brain » Markdown (arborescence PARA : `areas/`, `projects/`,
  `resources/`, `archives/`) : en retard / aujourd'hui / à venir, ajout, édition, coche, report — chaque écriture est
  **un commit git** dans la copie du brain, avec **Annuler** (revert de ce commit).
- Planning **Aujourd'hui / Semaine** avec capacité par jour, **routines** (`[every:: …]`) avec journal et séries.
- Navigateur du **brain** : arbre, lecteur de notes Markdown (assaini), recherche plein texte, carte des liens, liens cassés.
- **Demander au brain** (optionnel, LLM via un fichier de clé d'API, plafond mensuel et limite horaire).
- Objectifs, récompenses (points), favoris, listes, revue hebdomadaire.
- Notifications push (VAPID), FR/EN, palettes, PWA installable avec vue hors ligne et file d'écritures hors ligne.
- Page WhatsApp derrière une interface (adaptateur whatsmeow + client factice), éteinte par défaut.
- Auth : JWT Cloudflare Access vérifié **dans l'app** (fail closed) ; contournement de dev seulement sur `127.0.0.1` avec `APP_ENV=local`.

## Lancer en local avec le brain de démo

Prérequis : Go 1.27+, Node 24+, git, Python 3 (générateur du brain de démo).

```sh
npm ci && npm run build                 # Vite assets (the Go feature tests read the manifest)
go test ./...                            # tests run on the tiny fixture brain in tests/fixtures/brain
python3 demo/gen_brain.py demo-brain     # a FICTIONAL brain: 16 areas/projects, ~400 todos, ~300 notes (git repo)
cp .env.example .env                     # APP_ENV=local, ACCESS_DEV_BYPASS=true, 127.0.0.1:4380, BRAIN_PATH=demo-brain
go run . key:generate                    # writes APP_KEY into .env
go run . migrate --force                 # SQLite: sessions, cache, push subscriptions
go run .                                 # http://127.0.0.1:4380
```

`BRAIN_PATH` doit pointer vers une **copie** de brain : l'application y commite (sans jamais pousser). Le brain de démo est
entièrement fictif. Les dossiers privés (`areas/family`, `areas/kids`, `areas/finance`, `projects/legal`,
`resources/identity`) sont masqués sauf avec `BRAIN_SHOW_PRIVATE=true`.

## Production

Cet export ne contient pas les scripts de déploiement ni les unités systemd privés (ils décrivent un serveur précis).
À faire tourner derrière un reverse proxy et Cloudflare Access avec `APP_ENV=production`, `ACCESS_TEAM_DOMAIN`,
`ACCESS_AUD` et `ACCESS_ALLOWED_EMAILS` (voir `.env.example`) ; sans les deux premiers, l'application refuse toutes les
requêtes (fail closed).

## Benchmarks

La même application a été portée et mesurée quatre fois, dans la même session, avec le même protocole (dépôts frères : [Laravel Rust](https://github.com/kiru42/laravel-rust-cockpit), [Phoenix](https://github.com/kiru42/phoenix-liveview-cockpit), [Loco](https://github.com/kiru42/loco-cockpit)). `bench/` contient les scripts et les résultats bruts de **ce** portage ; le tableau ci-dessous reprend les médianes des quatre (VPS partagé de 6 vCPU, application limitée à 2 CPU, brain fictif identique ; méthode et min–max dans `bench/results/summary.json` de chaque dépôt).

| Mesure | [Laravel Go](https://github.com/kiru42/laravel-go-cockpit) | [Laravel Rust](https://github.com/kiru42/laravel-rust-cockpit) | [Phoenix](https://github.com/kiru42/phoenix-liveview-cockpit) | [Loco](https://github.com/kiru42/loco-cockpit) |
|---|---|---|---|---|
| Tâches (HTML), req/s à 16 connexions | 43 | 66 | 6 | 86 |
| Tâches (HTML), p95 à 16 connexions (ms) | 913 | 527 | 3 085 | 295 |
| Dossiers, req/s à 16 connexions | 51 | 95 | 15 | 226 |
| Mémoire au repos après démarrage, RSS (Mo) | 31,6 | 33,9 | 218,7 | 20,3 |
| Pic de mémoire sous charge, RSS (Mo) | 108,6 | 409,6 | 477,3 | 125,4 |
| Démarrage jusqu'au premier 200 (ms) | 88 | 37 | 3 948 | 51 |
| Build release à froid (s) | 191 | 748 | 130 | 518 |
| Build de dev après une modif (s) | 12,4 | 8,9 | 3,8 | 8,8 |
| Suite de tests (s) | 25,0 | 16,0 | 22,8 | 18,3 |
| Artefact livré (Mo) | 46,1 | 48,5 | 91,9 | 30,6 |
| CI GitHub Actions, médiane (s) | 59 | 102 | 30 | 59 |

## Licence

MIT © 2026 Kiruban Premkumar — voir [LICENSE](LICENSE). Le squelette de l'application vient du starter Laravel,
MIT © Laravel Holdings Inc. — voir [LICENSE-LARAVEL.md](LICENSE-LARAVEL.md).
