# laravel-go-cockpit

An **experimental** port of a personal productivity cockpit (a web UI over a Markdown "second brain" kept in git) to
[Laravel for Go](https://github.com/laravel/go) v0.2 (`go.laravel.com`, beta), with Inertia v3 + React + TypeScript + Tailwind v4.

It was written to compare frameworks on a real, non-trivial app: the same app was ported, feature for feature, to
Laravel for Go, Laravel for Rust, Phoenix LiveView and Loco. The original app stays in TypeScript.

> ⚠️ **Not maintained. No warranty. Not for production use as is.** Published as a reference for the comparison.
> Issues and PRs will most likely not be answered.

Version française : [README.fr.md](README.fr.md).

## Features

- **Todos** read from `Roadmap.md` files of a Markdown "second brain" (PARA layout: `areas/`, `projects/`, `resources/`,
  `archives/`): overdue / today / upcoming, add, edit, tick, postpone — every write is **one git commit** in the brain
  copy, with **Undo** (reverts that commit).
- **Today / Week** planner with capacity per weekday, **routines** (`[every:: …]`) with a routine log and streaks.
- **Brain** browser: folder tree, Markdown note reader (sanitised), full-text search, link map, broken-link review.
- **Ask the brain** (optional, LLM via an API key file, monthly spend cap and hourly rate limit).
- Goals, rewards (points), bookmarks, lists, weekly review.
- Web push (VAPID), FR/EN, colour palettes, installable PWA with an offline view and an offline write queue.
- WhatsApp page behind an interface (whatsmeow adapter + fake client), off by default.
- Auth: Cloudflare Access JWT verified **in the app** (fail closed); a dev bypass only on `127.0.0.1` with `APP_ENV=local`.

## Run it locally with the demo brain

Requirements: Go 1.27+, Node 24+, git, Python 3 (demo brain generator).

```sh
npm ci && npm run build                 # Vite assets (the Go feature tests read the manifest)
go test ./...                            # tests run on the tiny fixture brain in tests/fixtures/brain
python3 demo/gen_brain.py demo-brain     # a FICTIONAL brain: 16 areas/projects, ~400 todos, ~300 notes (git repo)
cp .env.example .env                     # APP_ENV=local, ACCESS_DEV_BYPASS=true, 127.0.0.1:4380, BRAIN_PATH=demo-brain
go run . key:generate                    # writes APP_KEY into .env
go run . migrate --force                 # SQLite: sessions, cache, push subscriptions
go run .                                 # http://127.0.0.1:4380
```

`BRAIN_PATH` must point to a **copy** of a brain: the app commits into it (never pushes). The demo brain is fully
fictional. Private folders (`areas/family`, `areas/kids`, `areas/finance`, `projects/legal`, `resources/identity`) are
hidden unless `BRAIN_SHOW_PRIVATE=true`.

## Production notes

This export leaves out the private deploy scripts and systemd units (they describe one particular server). Run it
behind a reverse proxy and Cloudflare Access with `APP_ENV=production`, `ACCESS_TEAM_DOMAIN`, `ACCESS_AUD` and
`ACCESS_ALLOWED_EMAILS` set (see `.env.example`); without the first two the app refuses every request (fail closed).

## Benchmarks

The same app was ported and measured four times, in the same session, with the same protocol (sister repos: [Laravel Rust](https://github.com/kiru42/laravel-rust-cockpit), [Phoenix](https://github.com/kiru42/phoenix-liveview-cockpit), [Loco](https://github.com/kiru42/loco-cockpit)). `bench/` holds the scripts and raw results of **this** port; the table below gives the medians of the four (shared 6-vCPU VPS, app limited to 2 CPUs, same fictional brain; method and min–max in each repo's `bench/results/summary.json`).

| Metric | [Laravel Go](https://github.com/kiru42/laravel-go-cockpit) | [Laravel Rust](https://github.com/kiru42/laravel-rust-cockpit) | [Phoenix](https://github.com/kiru42/phoenix-liveview-cockpit) | [Loco](https://github.com/kiru42/loco-cockpit) |
|---|---|---|---|---|
| Todos page (HTML), req/s at 16 connections | 43 | 66 | 6 | 86 |
| Todos page (HTML), p95 at 16 connections (ms) | 913 | 527 | 3,085 | 295 |
| Folders page, req/s at 16 connections | 51 | 95 | 15 | 226 |
| Idle memory after start, RSS (MB) | 31.6 | 33.9 | 218.7 | 20.3 |
| Peak memory under load, RSS (MB) | 108.6 | 409.6 | 477.3 | 125.4 |
| Startup to first 200 (ms) | 88 | 37 | 3,948 | 51 |
| Cold release build (s) | 191 | 748 | 130 | 518 |
| Dev rebuild after one edit (s) | 12.4 | 8.9 | 3.8 | 8.8 |
| Test suite run (s) | 25.0 | 16.0 | 22.8 | 18.3 |
| Shipped artefact (MB) | 46.1 | 48.5 | 91.9 | 30.6 |
| GitHub Actions CI, median (s) | 59 | 102 | 30 | 59 |

## License

MIT © 2026 Kiruban Premkumar — see [LICENSE](LICENSE). The application skeleton comes from the Laravel starter,
MIT © Laravel Holdings Inc. — see [LICENSE-LARAVEL.md](LICENSE-LARAVEL.md).
