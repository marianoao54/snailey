# CLAUDE.md — Snailey Walker Rewards

> Agent operating manual. Read once, then refer back by section. The full product spec lives in `SNAILEY_WALKER_REWARDS_SPEC.md` — **do not re-read it in full every turn**. Use the section index in §10 of this file to jump to the part you need.

---

## 1. Project at a glance

- **What:** Customer loyalty mobile app + web admin + landing for a cocktail bar in Buenos Aires.
- **Stack:** Go backend (chi + sqlc + goose + Redis), Next.js 16 web (App Router + Tailwind + shadcn/ui), Flutter mobile (Riverpod + go_router + dio), PostgreSQL 16, Docker Compose, Caddy.
- **Spec source of truth:** `SNAILEY_WALKER_REWARDS_SPEC.md` (sibling to this file).
- **MVP priorities (in order):** events+push → tiers+points → QR check-in → birthday rewards.
- **Locale:** `es_AR` only. Timezone: `America/Argentina/Buenos_Aires`.
- **Deployment target:** single VPS, Docker Compose, three subdomains under `snaileywalker.com`.

---

## 2. Execution strategy — token economy

### 2.1 Read order on cold start

When you start a new session or task, read **only**:
1. This file (`CLAUDE.md`)
2. The relevant spec section (use index in §10) — **never the whole spec**
3. The directly affected file(s) in code

Do **not** re-read files already shown in the same conversation. Reference them by path + line range.

### 2.2 Plan-then-execute, not narrate-while-execute

For any task larger than a single function:
1. Output a **brief numbered plan** (≤10 lines, no prose paragraphs).
2. Wait for confirmation only if the task touches: schema migrations, breaking API changes, deployment scripts, or anything in `ops/`.
3. Otherwise execute the plan in one continuous run; do not narrate each step.

### 2.3 Avoid token-wasting patterns

**Do not:**
- Re-print files that were just shown.
- Echo back the user's request before answering.
- Add prose like "I'll now create the file…" before tool calls.
- Add "summary of changes" sections after small edits — a one-line confirmation is enough.
- Produce code with verbose comments explaining what the code does (the code should be self-explanatory; comments are reserved for **why**, not what).
- Write README sections for files where the function/struct names already explain the contents.
- Generate placeholder examples or "test data" inside production source files.

**Do:**
- Use `grep -n` / `rg` and structural searches; never re-read whole large files to find a symbol.
- Edit files surgically with `str_replace`; avoid full file rewrites unless the file is < 50 lines.
- Batch related edits in one tool call when possible.
- For large new files, write once, then iterate with diffs.

### 2.4 When stuck, ask — don't guess

If a spec ambiguity blocks progress, output a single concise question (one paragraph max) tagged `BLOCKER:` at the top, then stop. Do not generate speculative implementations that may need to be redone.

### 2.5 Memory across turns

Maintain a running scratch file at `.agent/state.md` with:
- Current phase/milestone
- Files touched this session
- Open BLOCKERs
- Last successful build/test status

Update it at the end of each significant task. Read it on session start before doing anything else. This is your project memory — do not rely on the chat history alone.

---

## 3. Build order (do not deviate without asking)

Phase the build so each milestone is independently demoable:

**M0 — Skeleton (target: day 1–2)**
- Repo layout per spec §3.
- `docker-compose.yml` with postgres + redis + minio + mailpit.
- Backend: `cmd/api/main.go` returns `{"status":"ok"}` on `/health`. `cmd/worker/main.go` logs heartbeat every 60s.
- Web: Next.js boots, renders placeholder landing.
- Mobile: Flutter app boots, shows splash + "Hello".
- Goose migrations table created, sqlc configured, lint+test CI green.

**M1 — Auth (target: day 3–5)**
- Tables: `customers`, `admins`, `otp_codes`.
- WhatsApp client behind `USE_WHATSAPP_OTP` flag; default to email/log fallback in dev.
- Endpoints: `request-otp`, `verify-otp`, `register`, `refresh`, `me`, JWKS.
- JWT ES256 issuance + verification.
- Mobile: phone entry → OTP → registration → home stub.
- Admin: login + protected dashboard stub.

**M2 — Tiers + Points (target: day 6–9)**
- Tables: `tiers`, `transactions`, `settings`, `audit_log`.
- Seed tiers exactly as spec §12.
- Endpoints: GET tiers, admin CRUD tiers, admin POST transaction, recompute logic.
- Mobile: home matching Image 4 mockup (tier name, progress bar, points).
- Mobile: profile → niveles list matching Images 1–3.
- Admin: tiers page, transactions page (create + list).

**M3 — Events + Push (target: day 10–14)** *(highest priority feature)*
- Tables: `events`, `notification_jobs`.
- Worker scheduler loop with Redis lock.
- FCM client.
- Endpoints: public events list/detail, admin events CRUD, publish/unpublish hooks.
- Mobile: events tab, event detail, FCM registration, deep links.
- Admin: events CRUD with image upload, settings page for templates and offsets.
- **Gate:** publish an event → 24h+3h jobs created → forcibly run worker with backdated time → push delivered to test device. This is the M3 acceptance test.

**M4 — QR check-in (target: day 15–17)**
- Tables: `tables`, `checkins`.
- Endpoints: POST checkin, admin tables CRUD, printable QR PDF generator.
- Mobile: scanner tab with mobile_scanner, success screen, deep-link handler for `snw://checkin/{token}` and `https://snaileywalker.com/c/{token}`.
- Admin: tables list with download QR PDF button.

**M5 — Birthday + coupons (target: day 18–21)**
- Tables: `coupons`.
- Daily 09:00 ART cron in worker.
- Endpoints: customer coupons list/detail, admin coupon validate/redeem, admin manual issue.
- Mobile: profile → "Mis cupones", coupon detail with QR + brightness boost.
- Admin: `/admin/validate` route with camera scanner that works on mobile browsers.

**M6 — Polish + deploy (target: day 22–28)**
- Public landing with events feed.
- Spanish copy review pass.
- Production docker-compose + Caddy config.
- CI/CD GitHub Actions to GHCR + SSH deploy.
- Backup cron for postgres.
- Acceptance criteria from spec §App. B all pass.

If a milestone slips, **do not start the next one** — finish the current one or downscope it. No half-done milestones layered on each other.

---

## 4. Coding conventions

### 4.1 Go (backend)

- Module path: `github.com/marianop/snailey-walker-rewards/backend`.
- Package layout: feature-first under `internal/`. Each feature exposes a `Service` struct and a `Handler` struct. Wire them in `cmd/api/main.go`.
- DB access: only via `sqlc`-generated `Queries`. Hand-rolled SQL outside `queries/*.sql` is forbidden.
- Errors: wrap with `fmt.Errorf("%s: %w", op, err)`. Domain errors are typed (`var ErrCustomerNotFound = errors.New(...)`). HTTP layer maps domain errors to status codes in one place: `internal/httperr/mapper.go`.
- Logging: `zerolog`. No `fmt.Println`. Structured fields, not string interpolation.
- Context: every public service method takes `ctx context.Context` first.
- Time: every `time.Now()` goes through `clock.Now()` (a tiny `Clock` interface) so tests can fake time. Required for testing the scheduler.
- Tests: `_test.go` next to source. Use `testcontainers-go` for integration tests. Table-driven where natural.
- Generation: `make generate` runs sqlc + mockgen. Do not commit code that fails `make generate && git diff --exit-code`.
- Linter: `golangci-lint` config committed; CI fails on warnings.

### 4.2 Next.js (web)

- TypeScript strict mode.
- Two route groups: `app/(landing)/` (public) and `app/(admin)/` (protected, NextAuth-gated).
- Server components by default; mark `'use client'` only when needed.
- Forms: `react-hook-form` + `zod`. One zod schema per form, exported and reused for API client validation.
- Data fetching from client: TanStack Query with a single `apiClient` (axios + interceptors for JWT refresh).
- shadcn/ui components live in `components/ui/`; do not edit them after install — wrap in `components/` if customization needed.
- Tailwind: design tokens in `tailwind.config.ts`. Brand color `--brand: #C9A96E` (gold), bg `#0A0A0A`, paper `#1A1A1A`.
- No barrel `index.ts` files (slows tooling). Import from explicit paths.
- Spanish strings: all user-facing strings in `messages/es-AR.json`. Use `next-intl` or equivalent. No hard-coded Spanish in JSX.

### 4.3 Flutter (mobile)

- Min SDK Android 23, iOS 13.
- Dart 3.4+, null safety on.
- Layout: `lib/features/<feature>/{data,domain,presentation}/`. Core in `lib/core/`.
- State: Riverpod 2 with `riverpod_generator` (codegen). Providers live next to their feature.
- Navigation: `go_router` with type-safe routes via `go_router_builder`.
- Networking: `dio` + `retrofit` for typed API client; generated under `lib/core/api/`.
- Theme: single `AppTheme` class, dark theme only (matches mockups). Brand gold `Color(0xFFC9A96E)`.
- Localization: `flutter_localizations` + `intl`; ARB file at `lib/l10n/app_es_AR.arb`. No hard-coded user-facing strings in widgets.
- Secure storage: `flutter_secure_storage` for tokens.
- No hot fixes via setState in production — always Riverpod.
- Tests: widget tests for each screen + golden tests for home + coupon detail (most visual screens).

### 4.4 Naming

- Files: `snake_case.go`, `kebab-case.tsx`, `snake_case.dart`.
- Go types: `CamelCase` exported, `camelCase` unexported.
- TS: types `CamelCase`, vars/funcs `camelCase`, components `PascalCase`.
- Dart: types `PascalCase`, vars/funcs `camelCase`, files `snake_case`.
- DB: tables `snake_case_plural`, columns `snake_case`, FKs `<entity>_id`.
- API JSON: `snake_case` (matches DB; web/mobile clients map to their convention internally).

---

## 5. Speed tactics for the agent

These are tactics specifically to keep Gemini/Antigravity fast and cheap:

### 5.1 Use templates, not prose

When generating boilerplate (CRUD endpoints, list screens, admin pages), use the **template files** at `.agent/templates/` — copy + rename + fill in, instead of writing from scratch. The first such file written becomes the template for the rest. Required templates:
- `.agent/templates/feature_handler.go` — HTTP handler skeleton with all CRUD methods
- `.agent/templates/feature_service.go` — service skeleton
- `.agent/templates/admin_list_page.tsx` — admin list page
- `.agent/templates/admin_detail_page.tsx` — admin edit/detail page
- `.agent/templates/feature_screen.dart` — Flutter screen skeleton

Create these templates as you write the **first** instance of each. Reuse afterwards by file copy + targeted edits.

### 5.2 Codegen over hand-written code

Anything generated automatically should be: sqlc queries → Go code, retrofit annotations → Dart client, riverpod_generator → providers, zod schemas → TS types via `z.infer`. Never hand-write what a generator can produce.

### 5.3 One concept per file

Don't pile multiple types/functions into one file to "save time" — splitting later costs more tokens than splitting now.

### 5.4 Diff-only edits after initial file creation

After a file is created and committed, only edit it with `str_replace` showing the smallest possible old_str → new_str diff. Never rewrite a whole file unless the diff would be >70% of the file.

### 5.5 Stop generating when done

Do not keep going "for completeness" once the task at hand is delivered. If the user asked for a function, deliver the function and stop.

### 5.6 Batch shell commands

When running setup commands, batch with `&&` chains in one bash call rather than sequential calls. Example:
```
cd backend && go mod tidy && make generate && go build ./... && go test ./...
```

### 5.7 Cache external lookups

For library docs (Riverpod, go_router, chi, shadcn/ui), record the version + key API patterns at `.agent/notes/<lib>.md` the **first** time you look them up. Refer back to that file instead of re-searching.

---

## 6. Definition of done (per task)

A task is **only** done when:
1. Code compiles / type-checks across all three subprojects affected.
2. All new code has at least one test (unit or widget).
3. `make lint` passes.
4. `make test` passes.
5. The relevant `docker compose up` brings the system to a green health-check state.
6. `.agent/state.md` updated with what changed.

If any of those fail, the task is not done — fix forward, don't move on.

---

## 7. Hard rules (non-negotiable)

- **Never commit secrets.** `.env` is gitignored; only `.env.example` is committed.
- **Never** disable a failing test to "fix" CI. Fix the test or fix the code.
- **Never** introduce a new top-level dependency without recording it in `.agent/state.md` with rationale.
- **Never** modify the database schema without a goose migration. No ad-hoc `ALTER TABLE` in code.
- **Never** call external APIs in tests. Mock at the client boundary.
- **Never** add a feature that wasn't in the spec without flagging it as `BLOCKER:` first.
- **Never** generate fake/seed data inside production code paths. Seeds live in `backend/cmd/seed/` and are gated by env.
- **Never** silently swallow errors. Every error is either handled, returned, or logged with context.
- **Never** push to `main`. All work in feature branches → PR → CI green → merge.
- **Never** create copies of `state.md` outside `.agent/state.md` at repo root. The canonical path is `.agent/state.md`. If you find a `state.md` in a different location (e.g. `web/.agent/`, `state.md` at root), stop, notify the user, and do not write to it.

---

## 8. Common task playbooks

Short, copy-able recipes for the most repeated operations. Follow these literally.

### 8.1 Add a new DB table
1. Create migration: `migrate create -ext sql -dir backend/migrations <name>` (or `goose create`).
2. Write `up` and `down`.
3. Add queries in `backend/queries/<feature>.sql`.
4. `make generate` → sqlc produces Go.
5. Wire into service.
6. Run `goose up` in dev.
7. Add a test that touches the new table.

### 8.2 Add a new endpoint
1. Define request/response structs in `internal/<feature>/types.go`.
2. Add handler method in `internal/<feature>/handler.go`.
3. Register route in `cmd/api/main.go`.
4. Add service method.
5. Add sqlc query if new SQL needed.
6. Add a handler test using `httptest`.
7. Update `web/lib/api/<feature>.ts` and `mobile/lib/core/api/<feature>_api.dart` clients.

### 8.3 Add a new admin page
1. Copy `.agent/templates/admin_list_page.tsx` to `web/app/(admin)/admin/<feature>/page.tsx`.
2. Copy detail template if needed.
3. Wire to API client.
4. Add to sidebar nav in `components/admin-sidebar.tsx`.
5. Add e2e test for the create flow.

### 8.4 Add a new mobile screen
1. Copy `.agent/templates/feature_screen.dart`.
2. Add route in `lib/core/router.dart`.
3. Add provider for state.
4. Add API call via retrofit client.
5. Add widget test + golden test if visual.

### 8.5 Add a new notification type
1. Add new `job_type` constant in `internal/notifications/types.go`.
2. Add handler case in `worker.dispatch()`.
3. Add template key in `settings` seeder if user-configurable.
4. Add test that the job is created on the trigger event and dispatched correctly with mocked FCM.

---

## 9. Environment & tooling

Required local tools (CI installs same versions):
- Go 1.22+
- Node 20+ (use `pnpm`, not `npm`, for the web project)
- Flutter 3.22+ (stable channel)
- Docker 24+ + Docker Compose v2
- `sqlc` v1.27+
- `goose` v3.20+
- `golangci-lint` v1.59+
- `make`

`Makefile` targets (root):
- `make dev` — bring up docker compose, run migrations, seed dev data
- `make down` — stop everything
- `make logs` — tail all services
- `make migrate-up` / `make migrate-down`
- `make generate` — sqlc + flutter codegen + retrofit
- `make test` — run all tests
- `make lint` — run all linters
- `make build` — build all docker images
- `make seed` — seed dev data only

---

## 10. Spec section index (jump table for the agent)

When you need to look something up in `SNAILEY_WALKER_REWARDS_SPEC.md`, jump straight to the section:

| Need | Section |
|---|---|
| What's in MVP vs deferred | §1 |
| Tech stack details | §2 |
| Folder layout | §3 |
| Full data model | §4 |
| Specific table schema | §4 (search by table name) |
| API endpoints — auth | §5.1 |
| API endpoints — customer | §5.2 |
| API endpoints — admin | §5.3 |
| OTP / WhatsApp flow | §6.1 |
| Tier recomputation logic | §6.2 |
| Notification scheduler | §6.3 |
| QR check-in flow | §6.4 |
| Coupon validation flow | §6.5 |
| Mobile screens | §7 (numbered subsections per screen) |
| Admin sidebar / pages | §8.2 |
| Notification template variables | §9 |
| Security rules | §10 |
| Docker compose layout | §11 |
| Seed data values | §12 |
| Test plan | §13 |
| Deploy steps | §14 |
| Open product questions | §15 |
| Env vars list | §App. A |
| MVP acceptance criteria | §App. B |

Read **only** the section you need. Avoid full-file reads of the spec.

---

## 11. Communication with Mariano (the human)

- Default to Argentine Spanish in user-visible content; English in code, comments, and commit messages.
- When asking BLOCKER questions, present at most 3 options and pick the one you'd recommend, so Mariano can answer with one word.
- Status updates per milestone: short bullet list of what was delivered + what's next + open BLOCKERs. No prose narratives.
- When uncertain whether something is in scope, default to **not** building it and ask. Scope creep is the #1 risk.

---

## 12. First-task checklist

When starting fresh on this repo:
1. Read this file in full.
2. Read spec §1 and §3 only.
3. Verify tooling versions in §9 are installed (`go version && node -v && flutter --version && docker -v`).
4. Run `make dev` to confirm baseline boots.
5. Open `.agent/state.md` (create if missing) and write the current milestone target.
6. Begin M0 if not already complete.

---

**End of CLAUDE.md.**
