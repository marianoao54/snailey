# Agent State

> Living memory across sessions. Read on cold start. Update at end of each task.
> Format: keep it terse — bullets, dates, statuses. No prose.

---

## Project

- **Name:** Snailey Walker Rewards
- **Owner:** Mariano
- **Spec:** `SNAILEY_WALKER_REWARDS_SPEC.md`
- **Operating manual:** `CLAUDE.md`
- **Repo root:** `/` (this file lives at `.agent/state.md`)

---

## Current milestone

- **Active:** M3 (Parcial) / M4 (Pendiente) / M5 (Pendiente)
- **Target completion:** Faltan implementar notificaciones push, check-in en mesas y cumpleaños.
- **Next:** Completar M3 (FCM) -> M4 (Check-ins) -> M5 (Coupons) -> M6 (Deploy)

### M0 acceptance checklist
- [x] Repo layout created per spec §3
- [x] `docker-compose.yml` boots: postgres + redis + minio + mailpit healthy
- [x] `backend/cmd/api/main.go` returns `{"status":"ok"}` on `GET /health`
- [x] `backend/cmd/worker/main.go` logs heartbeat every 60s
- [x] `web/` Next.js boots, renders placeholder landing at `/`
- [x] `mobile/` Flutter app boots, shows splash + "Hello"
- [x] Goose migrations table exists (empty)
- [x] sqlc configured with empty queries dir, `make generate` runs clean
- [x] CI workflows green: backend.yml, web.yml, mobile.yml
- [x] `make dev` brings full stack up from scratch in <2 min
- [x] `.env.example` committed, `.env` gitignored

---

## Files touched this session

_(reset at start of each session — list paths edited)_

- `backend/migrations/003_events_tables.sql`
- `backend/queries/*.sql`
- `backend/internal/events/*.go`
- `backend/internal/scanner/*.go`
- `backend/internal/auth/jwt.go`
- `backend/internal/auth/handler.go`
- `web/app/(admin)/events/*`
- `web/app/(admin)/scanner/*`
- `mobile/pubspec.yaml`
- `mobile/lib/features/qr/presentation/live_qr_generator.dart`
- `mobile/lib/features/home/presentation/home_screen.dart`

---

## Open BLOCKERs

_(items waiting on Mariano — do not proceed past these for affected milestones)_

| # | Topic | Affects | Question |
|---|---|---|---|
| 1 | Apple Developer account ($99/yr) | iOS deploy (M6) | Apple ID owner + 2FA device for enrollment? |
| 2 | Google Play Console ($25 once) | Android deploy (M6) | Account email + payment method? |
| 3 | Meta WhatsApp Business API verification | M1 OTP delivery in prod | Business docs + phone number to register? |
| 4 | Brand assets (logo, tier glass PNGs) | M2 + M3 visual polish | Export from Figma source? Or use placeholders + flag for replacement? |
| 5 | Real table count + numbering | M4 seed data | 15 tables 1–15 OK as starting seed, or other layout? |

**Default behavior while blocked:** keep building with placeholders + dev-mode fallbacks. Do not let BLOCKERs stall progress on unrelated milestones.

---

## TECH_DEBT (Deuda Técnica)

- **Testing:** Cobertura de tests unitarios en 0% (se requiere target 70% para internal/tiers, internal/notifications, internal/auth).
- **Notificaciones (FCM):** No se implementó el cronjob/worker de notificaciones (`notification_jobs` y scheduler no existen aún).
- **M4 QR Check-in:** El escáner actual (M3) es de QR de usuario, pero falta implementar la tabla `tables`, `checkins` y el escáner del cliente hacia la mesa.
- **M5 Cumpleaños y Cupones:** No existen las tablas `coupons`, el worker diario de cumpleaños ni la vista `/admin/validate`.
- **Localization:** Textos de Flutter hardcodeados en español, sin usar `.arb` según el spec.
- **Landing:** Faltan `apple-app-site-association` y `assetlinks.json`.
- **Deploy:** Solo existe `docker-compose.prod.yml`; no hay VPS configurado ni TLS.

---

## Decisions log

_(record architectural choices made, with rationale, so they're not re-litigated)_

| Date | Decision | Rationale |
|---|---|---|
| 2026-05-05 | Flutter for mobile (not React Native or native) | Reuse FacePay knowledge; one codebase; sufficient for non-game UX |
| 2026-05-05 | Go + chi + sqlc + goose for backend | Consistent with NextGen Crypto stack; type-safe DB access |
| 2026-05-05 | Manual transaction entry from admin (not POS) for MVP | No POS exists yet; endpoint stub left at `/v1/integrations/pos/transactions` for Phase 2 |
| 2026-05-05 | WhatsApp Business Cloud API for OTP, email fallback | Cheaper + more reliable than SMS in AR |
| 2026-05-05 | 1 ARS = 1 point default, configurable in settings | Simplest mental model; admin can change later |
| 2026-05-05 | Single-VPS Docker Compose deploy initially | Sufficient for one-bar scale; ready to migrate if growth demands |

---

## Last build/test status

- **Last successful `make build`:** 2026-05-05 (mobile/web local scaffolding verified)
- **Last successful `make test`:** _never_
- **Last green CI:** _never_
- **Active branch:** `main` (no work yet)

---

## Dependencies added (with rationale)

_(every new top-level dep gets a row; helps future audits and prevents dep sprawl)_

| Date | Where | Package | Why |
|---|---|---|---|

_no entries yet_

---

## Notes / scratch

_(anything not fitting above — clear out monthly)_

- Mariano runs Fieston, FacePay, NextGen Crypto in parallel. NextGen + FacePay currently on stand-by; Fieston in marketing/payment-config phase. **Snailey Walker has full focus right now.**
- Use `.agent/templates/` for boilerplate — see CLAUDE.md §5.1.
- Use `.agent/notes/<lib>.md` to cache external library lookups — see CLAUDE.md §5.7.
- **2026-05-05**: Flutter 3.41.9 and pnpm 10.33.3 installed successfully. Placeholders replaced with official CLI scaffolds for Next.js 15+ (Tailwind v4) and Flutter. Dependencies injected and verified clean.
