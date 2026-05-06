# Snailey Walker Rewards — Full Product Specification

**Version:** 1.0  
**Date:** May 2026  
**Owner:** Mariano  
**Execution:** Antigravity (autonomous build)  
**Target:** MVP (Phase 1) deployable in 4–6 weeks

---

## 0. Executive Summary

Snailey Walker Rewards is a customer loyalty platform for Snailey Walker, a cocktail bar in Palermo, Buenos Aires. It consists of:

1. A **Flutter mobile app** (Android + iOS) for customers — login by phone, view current loyalty tier and points, see upcoming events, scan QR at the table to check in, receive push notifications for events and birthday rewards, and redeem coupons.
2. A **Next.js web admin** for the bar staff — create/edit events, configure loyalty tiers and rewards, configure notification timings, manage customers, register consumption transactions manually until POS integration is built, validate redemption coupons.
3. A **Next.js public landing page** at `snaileywalker.com` with download links for the apps and a public events feed.
4. A **Go backend** (REST API + background scheduler worker) backed by PostgreSQL and Redis, running in Docker.

The MVP delivers the four prioritized features in order: events + push notifications, points + tiers, QR table check-in, birthday rewards.

---

## 1. Product Scope (Phase 1 / MVP)

### In Scope

- Customer authentication via phone number + WhatsApp OTP
- Customer profile: name, phone, email (optional), birthday, current tier, current points, lifetime points, visit count
- 5 loyalty tiers (matching mockups): The Regular (5,000 pts), The Classic (10,000 pts), The Ritual (20,000 pts), The House Legend (30,000 pts), The Inner Circle (50,000 pts) — all values **configurable from admin**
- Tier benefits display: 5% off drinks Thu/Fri + 15-min extended Happy Hour (configurable per tier)
- Events: title, description, hero image, start datetime, end datetime, location (default = Snailey Walker), optional ticket URL or RSVP toggle
- Push notifications for events: configurable timings (default 24h before + 3h before), customizable message templates
- QR table check-in: each table has a unique printed QR; scanning records a visit with table number and timestamp
- Manual consumption transactions: admin/staff enter ticket amount + customer ID → points credited automatically (rule: **1 ARS = 1 point**, configurable multiplier in admin)
- Birthday cron: daily job at 09:00 ART scans birthdays → sends push + creates birthday coupon (configurable: gift item + validity window)
- Coupon system: each coupon has a unique QR code; staff validates from a separate "validator" mode in the admin web (or a lightweight staff app view) by scanning the customer's QR
- Admin web: full CRUD for events, tiers, customers, transactions, coupons; settings page for notification timings, points multiplier, message templates
- Public landing page with hero, current/upcoming events feed, download buttons for Play Store / App Store

### Out of Scope (deferred to Phase 2 / 3)

- POS integration (Phase 2 — endpoint stub left ready)
- Mozo / waiter mobile app for table-side ticket entry (Phase 2 — admin web works on mobile in the meantime)
- Consumption pattern analysis ("le gusta la Sprite") (Phase 3)
- Inactivity-triggered campaigns (Phase 3)
- Instagram auto-import (explicitly rejected — manual event load only)
- In-app payments
- Reservations / table booking
- Multi-venue support (architected for it but only one tenant in MVP)

---

## 2. Tech Stack

### Backend

- **Language:** Go 1.22+
- **HTTP framework:** `chi` router (consistent with NextGen Crypto patterns)
- **DB:** PostgreSQL 16
- **Cache + queue:** Redis 7
- **ORM / SQL:** `sqlc` (type-safe Go from SQL) + `goose` for migrations
- **Auth:** ES256 JWT with JWKS endpoint (consistent with NextGen Crypto)
- **Push:** Firebase Cloud Messaging (FCM) for native push to Flutter app
- **OTP / WhatsApp:** WhatsApp Business Cloud API (Meta) — fallback to email OTP if WhatsApp delivery fails
- **Email (fallback + transactional):** Resend or SES
- **Image storage:** S3-compatible (MinIO in dev, AWS S3 or Cloudflare R2 in prod)
- **QR generation:** `github.com/skip2/go-qrcode`
- **Scheduler:** background worker process running as separate binary, reads scheduled jobs from `notification_jobs` table polled every 60s, uses Redis distributed lock for safety with multiple workers

### Web (Admin + Landing)

- **Framework:** Next.js 14 (App Router), TypeScript
- **UI:** TailwindCSS + shadcn/ui
- **Forms:** react-hook-form + zod
- **Data fetching:** TanStack Query
- **Auth:** Admin login via NextAuth with credentials provider against backend `/auth/admin/login`
- **Image upload:** direct-to-S3 with presigned URLs from backend

### Mobile (Customer App)

- **Framework:** Flutter 3.22+
- **State management:** Riverpod 2.x
- **Navigation:** go_router
- **Networking:** dio + retrofit
- **Auth storage:** flutter_secure_storage
- **QR scanning:** mobile_scanner
- **Push:** firebase_messaging
- **Local notifications:** flutter_local_notifications
- **Localization:** Spanish (Argentina) only in MVP (`es_AR`)

### Infrastructure

- **Orchestration:** Docker Compose for development
- **Production:** single-VPS Docker Compose deploy (Hetzner CCX or similar) initially; ready to migrate to ECS or Fly.io if scale demands
- **TLS:** Caddy reverse proxy with automatic Let's Encrypt
- **Domains:**
  - `snaileywalker.com` → landing
  - `app.snaileywalker.com` → admin web
  - `api.snaileywalker.com` → backend API
- **CI/CD:** GitHub Actions builds Docker images, pushes to GHCR, deploys via SSH to VPS
- **Observability:** structured logs (zerolog), Prometheus metrics endpoint, optional Grafana

---

## 3. Repository Layout

Single monorepo, four top-level directories:

```
snailey-walker-rewards/
├── backend/                    # Go API + worker
│   ├── cmd/
│   │   ├── api/               # main.go for HTTP API
│   │   └── worker/            # main.go for scheduler worker
│   ├── internal/
│   │   ├── auth/              # JWT, OTP, JWKS
│   │   ├── customers/
│   │   ├── events/
│   │   ├── tiers/
│   │   ├── transactions/
│   │   ├── coupons/
│   │   ├── checkins/
│   │   ├── notifications/     # FCM client + WhatsApp client + scheduler
│   │   ├── admin/             # admin-only endpoints
│   │   ├── storage/           # S3 client
│   │   └── db/                # sqlc generated + migrations
│   ├── migrations/            # goose .sql files
│   ├── queries/               # sqlc input .sql files
│   ├── Dockerfile
│   └── go.mod
├── web/                       # Next.js admin + landing (single Next.js app, two route groups)
│   ├── app/
│   │   ├── (landing)/         # public landing routes
│   │   └── (admin)/           # /admin/* routes, protected
│   ├── components/
│   ├── lib/
│   ├── Dockerfile
│   └── package.json
├── mobile/                    # Flutter app
│   ├── lib/
│   │   ├── features/
│   │   │   ├── auth/
│   │   │   ├── home/
│   │   │   ├── events/
│   │   │   ├── checkin/
│   │   │   ├── coupons/
│   │   │   └── profile/
│   │   ├── core/              # api client, theme, routing
│   │   └── main.dart
│   ├── android/
│   ├── ios/
│   └── pubspec.yaml
├── ops/
│   ├── docker-compose.yml     # dev
│   ├── docker-compose.prod.yml
│   ├── Caddyfile
│   └── deploy.sh
├── .github/workflows/
│   ├── backend.yml
│   ├── web.yml
│   └── mobile.yml
└── README.md
```

---

## 4. Data Model (PostgreSQL)

All IDs are UUIDv7 (sortable by time). All timestamps `timestamptz`. All money in `bigint` representing cents (avoid floats). Soft delete via `deleted_at` where noted.

### `customers`
| Column | Type | Notes |
|---|---|---|
| id | uuid PK | |
| phone | text UNIQUE NOT NULL | E.164 format, e.g. `+5491155551234` |
| email | text UNIQUE | nullable |
| first_name | text NOT NULL | |
| last_name | text | nullable |
| birthday | date | nullable, used for birthday cron |
| tier_id | uuid FK → tiers.id | nullable; null = no tier yet |
| current_points | bigint NOT NULL DEFAULT 0 | usable balance |
| lifetime_points | bigint NOT NULL DEFAULT 0 | for tier calculation, never decreases |
| visit_count | int NOT NULL DEFAULT 0 | |
| fcm_token | text | latest device token for push |
| locale | text NOT NULL DEFAULT 'es_AR' | |
| created_at | timestamptz NOT NULL DEFAULT now() | |
| updated_at | timestamptz NOT NULL DEFAULT now() | |
| last_visit_at | timestamptz | nullable |

Indexes: `phone`, `email`, `tier_id`, `(birthday)` partial where `birthday IS NOT NULL`.

### `tiers`
| Column | Type | Notes |
|---|---|---|
| id | uuid PK | |
| name | text NOT NULL | "The Regular", etc. |
| slug | text UNIQUE NOT NULL | "the-regular" |
| points_required | bigint NOT NULL | lifetime points threshold |
| sort_order | int NOT NULL | display order |
| image_url | text | tier glass image |
| description | text | short tagline |
| benefits_json | jsonb NOT NULL DEFAULT '[]' | array of `{title, description}` |
| created_at | timestamptz NOT NULL | |
| updated_at | timestamptz NOT NULL | |

Seed data matches the mockups exactly. Admin can edit values, names, benefits.

### `events`
| Column | Type | Notes |
|---|---|---|
| id | uuid PK | |
| title | text NOT NULL | |
| description | text | rich text / markdown |
| hero_image_url | text | S3 url |
| starts_at | timestamptz NOT NULL | |
| ends_at | timestamptz | nullable |
| location | text NOT NULL DEFAULT 'Snailey Walker' | |
| ticket_url | text | nullable external URL |
| is_published | bool NOT NULL DEFAULT false | only published events visible to customers |
| send_24h_notification | bool NOT NULL DEFAULT true | |
| send_3h_notification | bool NOT NULL DEFAULT true | |
| custom_notification_message | text | overrides template if set |
| created_at | timestamptz NOT NULL | |
| updated_at | timestamptz NOT NULL | |

Index: `(is_published, starts_at)`.

### `tables` (physical bar tables)
| Column | Type | Notes |
|---|---|---|
| id | uuid PK | |
| number | text UNIQUE NOT NULL | "1", "12", "VIP-1" |
| qr_token | text UNIQUE NOT NULL | random 32-char token printed on QR |
| is_active | bool NOT NULL DEFAULT true | |
| created_at | timestamptz NOT NULL | |

QR content = `https://snaileywalker.com/c/{qr_token}` — deep links into app, falls back to web if app not installed.

### `checkins`
| Column | Type | Notes |
|---|---|---|
| id | uuid PK | |
| customer_id | uuid FK NOT NULL | |
| table_id | uuid FK NOT NULL | |
| checked_in_at | timestamptz NOT NULL DEFAULT now() | |

Unique partial index: `(customer_id, table_id, date_trunc('day', checked_in_at))` to prevent duplicate same-day checkins on same table.

Trigger / app logic: on insert, increment `customers.visit_count` and update `customers.last_visit_at`.

### `transactions`
| Column | Type | Notes |
|---|---|---|
| id | uuid PK | |
| customer_id | uuid FK NOT NULL | |
| amount_cents | bigint NOT NULL | total ticket amount in ARS cents |
| points_earned | bigint NOT NULL | computed at write time |
| source | text NOT NULL | enum: `manual_admin`, `pos_api` (future) |
| reference_external_id | text | nullable, for future POS integration idempotency |
| notes | text | |
| created_by_admin_id | uuid FK → admins.id | nullable for `pos_api` source |
| created_at | timestamptz NOT NULL DEFAULT now() | |

Unique constraint: `(source, reference_external_id)` where `reference_external_id IS NOT NULL` — prevents duplicate POS imports.

On insert: increment `customers.current_points`, `customers.lifetime_points`. Re-evaluate tier (see §6.2).

### `coupons`
| Column | Type | Notes |
|---|---|---|
| id | uuid PK | |
| customer_id | uuid FK NOT NULL | |
| code | text UNIQUE NOT NULL | random 12-char alphanumeric |
| qr_payload | text NOT NULL | what's encoded in the QR |
| title | text NOT NULL | e.g. "Birthday gift: free House cocktail" |
| description | text | |
| reward_type | text NOT NULL | enum: `birthday_gift`, `tier_promo`, `manual` |
| valid_from | timestamptz NOT NULL | |
| valid_until | timestamptz NOT NULL | |
| redeemed_at | timestamptz | nullable |
| redeemed_by_admin_id | uuid FK → admins.id | nullable |
| created_at | timestamptz NOT NULL | |

Index: `(customer_id, redeemed_at, valid_until)`.

### `admins`
| Column | Type | Notes |
|---|---|---|
| id | uuid PK | |
| email | text UNIQUE NOT NULL | |
| password_hash | text NOT NULL | argon2id |
| name | text NOT NULL | |
| role | text NOT NULL | enum: `superadmin`, `staff` |
| is_active | bool NOT NULL DEFAULT true | |
| created_at | timestamptz NOT NULL | |

`staff` can validate coupons + register transactions. `superadmin` can do everything including managing admins, tiers, settings.

### `notification_jobs`
Background scheduler queue.
| Column | Type | Notes |
|---|---|---|
| id | uuid PK | |
| job_type | text NOT NULL | `event_24h`, `event_3h`, `birthday`, `manual_broadcast` |
| target_type | text NOT NULL | `customer`, `all_customers`, `tier` |
| target_id | uuid | nullable depending on target_type |
| event_id | uuid FK → events.id | nullable |
| scheduled_for | timestamptz NOT NULL | |
| status | text NOT NULL DEFAULT 'pending' | `pending`, `processing`, `done`, `failed` |
| attempts | int NOT NULL DEFAULT 0 | |
| last_error | text | |
| payload_json | jsonb | extra data e.g. message template overrides |
| created_at | timestamptz NOT NULL | |
| processed_at | timestamptz | |

Index: `(status, scheduled_for)`.

### `settings` (key-value store for admin-configurable globals)
| Column | Type | Notes |
|---|---|---|
| key | text PK | |
| value_json | jsonb NOT NULL | |
| updated_at | timestamptz NOT NULL | |
| updated_by_admin_id | uuid FK | |

Seeded keys (with defaults):
- `points_per_ars` → `1` (1 point per ARS, can change to 0.5 etc.)
- `event_notification_offsets_hours` → `[24, 3]`
- `event_notification_template_24h` → `"Mañana en Snailey Walker: {event_title}. Te esperamos a las {event_time_short}."`
- `event_notification_template_3h` → `"En 3 horas: {event_title}. Reservá tu lugar."`
- `birthday_template` → `"¡Feliz cumple, {first_name}! Tenés un regalo esperándote en Snailey Walker. Mostrá este cupón hasta el {coupon_expires_short}."`
- `birthday_gift_title` → `"Cóctel de la casa cortesía de Snailey Walker"`
- `birthday_coupon_validity_days` → `30`
- `tier_recompute_on_transaction` → `true`

### `otp_codes`
| Column | Type | Notes |
|---|---|---|
| id | uuid PK | |
| phone | text NOT NULL | |
| code_hash | text NOT NULL | bcrypt of 6-digit code |
| purpose | text NOT NULL | `login`, `register` |
| expires_at | timestamptz NOT NULL | 5 min |
| consumed_at | timestamptz | |
| attempts | int NOT NULL DEFAULT 0 | max 5 |
| created_at | timestamptz NOT NULL | |

Index: `(phone, created_at DESC)`. Rate limit: max 3 OTPs per phone per hour, max 1 every 60s.

---

## 5. Backend API

Base URL: `https://api.snaileywalker.com`. All responses JSON. Errors follow:
```json
{ "error": { "code": "INVALID_OTP", "message": "El código es incorrecto", "details": {} } }
```

Auth header on protected routes: `Authorization: Bearer <jwt>`.

### 5.1 Public — Customer Auth

#### `POST /v1/auth/request-otp`
Request body:
```json
{ "phone": "+5491155551234" }
```
Sends 6-digit OTP via WhatsApp Business API. Falls back to email if customer exists with email and WA fails. Returns `204 No Content`. Rate limited.

#### `POST /v1/auth/verify-otp`
Request body:
```json
{ "phone": "+5491155551234", "code": "123456" }
```
On success: if customer exists → returns `{ access_token, refresh_token, customer, is_new: false }`. If new phone → returns `{ registration_token, is_new: true }` (a short-lived JWT for completing registration).

#### `POST /v1/auth/register`
Authorization: `Bearer <registration_token>`. Body:
```json
{ "first_name": "Mariano", "last_name": "Pérez", "email": "...", "birthday": "1990-05-12" }
```
Creates customer, returns `{ access_token, refresh_token, customer }`.

#### `POST /v1/auth/refresh`
Body: `{ "refresh_token": "..." }` → new access token.

#### `GET /.well-known/jwks.json`
Public JWKS endpoint for token verification.

### 5.2 Customer (Authenticated)

All require `Bearer <access_token>`.

#### `GET /v1/me`
Returns full customer object including `tier`, `current_points`, `lifetime_points`, `next_tier`, `points_to_next_tier`, `visit_count`.

#### `PATCH /v1/me`
Partial update: `first_name`, `last_name`, `email`, `birthday`.

#### `POST /v1/me/fcm-token`
Body: `{ "fcm_token": "..." }`. Stores latest device token for push.

#### `GET /v1/tiers`
Returns all active tiers ordered by `sort_order`.

#### `GET /v1/events`
Query: `?upcoming=true&limit=20&cursor=...`. Returns published events.

#### `GET /v1/events/:id`
Single event detail.

#### `POST /v1/checkins`
Body: `{ "qr_token": "abc123..." }` (the token scanned from the table QR). Creates checkin, returns `{ checkin, table: { number }, message: "Check-in en mesa 12 registrado" }`. Idempotent per day.

#### `GET /v1/coupons`
Query: `?status=active|redeemed|expired`. Returns customer's coupons. Default `active`.

#### `GET /v1/coupons/:id`
Returns coupon with full QR payload for display.

### 5.3 Admin (Authenticated as admin)

Base path `/v1/admin/*`. Requires admin JWT.

#### Auth
- `POST /v1/admin/auth/login` → `{ email, password }` → `{ access_token, refresh_token, admin }`

#### Events
- `GET /v1/admin/events` (list with filters)
- `POST /v1/admin/events` (create)
- `GET /v1/admin/events/:id`
- `PATCH /v1/admin/events/:id`
- `DELETE /v1/admin/events/:id`
- `POST /v1/admin/events/:id/publish` → schedules notification jobs
- `POST /v1/admin/events/:id/unpublish` → cancels pending notification jobs
- `POST /v1/admin/events/:id/upload-image` → returns S3 presigned PUT URL

#### Customers
- `GET /v1/admin/customers` (search by name/phone/email, filter by tier, paginated)
- `GET /v1/admin/customers/:id` (full profile + transactions + checkins + coupons)
- `PATCH /v1/admin/customers/:id`
- `POST /v1/admin/customers/:id/adjust-points` → manual adjustment with reason (audited)

#### Transactions
- `GET /v1/admin/transactions` (filterable by date, customer)
- `POST /v1/admin/transactions` → `{ customer_id, amount_cents, notes }` → creates txn, credits points, recomputes tier
- `DELETE /v1/admin/transactions/:id` → reverses (decrements points; only superadmin)

#### Tiers
- `GET /v1/admin/tiers`
- `POST /v1/admin/tiers`
- `PATCH /v1/admin/tiers/:id`
- `DELETE /v1/admin/tiers/:id` (soft delete; not allowed if customers exist on it)
- `POST /v1/admin/tiers/recompute-all` → background job to recompute every customer's tier

#### Tables
- `GET /v1/admin/tables`
- `POST /v1/admin/tables` → returns table with `qr_token` and a downloadable PDF of the printable QR
- `PATCH /v1/admin/tables/:id`
- `DELETE /v1/admin/tables/:id`
- `GET /v1/admin/tables/:id/qr.pdf` → printable QR PDF

#### Coupons
- `GET /v1/admin/coupons`
- `POST /v1/admin/coupons` → manually issue coupon to customer
- `POST /v1/admin/coupons/validate` → `{ qr_payload }` → returns `{ valid, coupon, customer }` without redeeming (preview)
- `POST /v1/admin/coupons/redeem` → `{ qr_payload }` → marks redeemed, returns confirmation

#### Settings
- `GET /v1/admin/settings`
- `PATCH /v1/admin/settings` → bulk update key-value pairs

#### Broadcasts (manual notifications)
- `POST /v1/admin/broadcasts` → `{ target: "all"|"tier:<id>"|"customer:<id>", title, body, deeplink }` → creates notification job(s)

#### Future POS endpoint (stub, documented but locked behind feature flag)
- `POST /v1/integrations/pos/transactions` → API-key auth header `X-POS-Key`. Body matches a generic schema. Idempotent via `external_id`. Locked in MVP — returns 501 until feature flag enabled.

---

## 6. Core Logic

### 6.1 OTP Flow (WhatsApp Business API)

1. Customer enters phone in app → app calls `POST /v1/auth/request-otp`.
2. Backend generates 6-digit code, hashes with bcrypt, stores in `otp_codes` with 5-min expiry.
3. Backend sends WhatsApp message via Meta Cloud API using a pre-approved template named `login_otp` with one variable `{{1}}` = code.
4. If WA send fails (and customer email exists), send via email as fallback. Log delivery channel.
5. Customer enters code → `POST /v1/auth/verify-otp`. Backend hashes input, compares, increments attempts, marks consumed on success.
6. Issue ES256 JWT (15-min access) + opaque refresh token (30 days, stored hashed in DB).

**WhatsApp template approval** — Antigravity must coordinate with Mariano to register a Meta Business Account and submit a template for approval (1–2 day process). Until approved, MVP uses email OTP fallback for testing. Spec the WA client behind a `USE_WHATSAPP_OTP=true` env flag.

### 6.2 Tier Recomputation

Triggered after every transaction. Pseudocode:
```
function recomputeTier(customer):
    tiers = SELECT * FROM tiers WHERE deleted_at IS NULL ORDER BY points_required DESC
    for tier in tiers:
        if customer.lifetime_points >= tier.points_required:
            if customer.tier_id != tier.id:
                customer.tier_id = tier.id
                emit_event(TierUpgraded, customer, tier)  # could trigger push
            return
    customer.tier_id = NULL  # below first tier
```

Notes:
- `lifetime_points` never decreases (used for tier).
- `current_points` could decrease in the future when redeeming point-based rewards (out of MVP scope but reserved).
- Tier downgrades do not happen automatically. If admin lowers `points_required`, run `recompute-all`.

### 6.3 Notification Scheduler (Worker)

The `worker` binary is a separate process. It does:

**Loop every 60s:**
1. Acquire Redis lock `nw:scheduler:tick` (TTL 50s) — only one worker processes at a time.
2. `SELECT ... FROM notification_jobs WHERE status='pending' AND scheduled_for <= now() ORDER BY scheduled_for LIMIT 100 FOR UPDATE SKIP LOCKED`
3. For each job: mark `processing`, dispatch, mark `done` or `failed` (with retry: max 3 attempts, exponential backoff via re-scheduling for `now() + 2^attempts minutes`).

**Daily birthday cron (09:00 ART):**
1. `SELECT customers WHERE date_part('month',birthday)=X AND date_part('day',birthday)=Y`.
2. For each: create coupon (validity = `birthday_coupon_validity_days` from setting), enqueue `birthday` notification with templated body.

**Event publish hook:**
When admin calls `POST /events/:id/publish`:
- For each offset in `event_notification_offsets_hours` (and per-event toggles):
  - Compute `scheduled_for = event.starts_at - offset_hours`
  - If `scheduled_for > now()`, insert `notification_jobs` row with `target_type='all_customers'`, `event_id=...`, `job_type='event_24h'`/`event_3h`/etc.

**Unpublish hook:**
- `UPDATE notification_jobs SET status='cancelled' WHERE event_id=? AND status='pending'`

**Push delivery:**
- Resolves target customers → fetches FCM tokens → calls FCM HTTP v1 with batched messages (max 500/batch). Removes invalid tokens on `UNREGISTERED` error. Falls back to WhatsApp message for customers without an FCM token if `notification_jobs.payload_json.allow_wa_fallback=true`.

### 6.4 QR Check-in Flow

1. Customer opens app → taps scanner tab → scans table QR.
2. App parses QR — expects `https://snaileywalker.com/c/{qr_token}` → extracts `qr_token`.
3. App calls `POST /v1/checkins` with `qr_token`.
4. Backend validates token → looks up `tables` row → if `is_active`, creates `checkins` row (idempotent on same-day same-table).
5. Returns confirmation; app shows toast/screen "Check-in en mesa 12 registrado · ¡Disfrutá!".
6. Deep link fallback: if QR opened in browser without app, redirect to landing page with "Abrir en la app" / Play Store / App Store buttons.

### 6.5 Coupon Validation by Staff

Staff opens admin web on a phone → `/admin/validate` → camera scanner → scans coupon QR from customer's app → backend returns `{ valid, coupon, customer, expired, already_redeemed }` → staff taps "Canjear" → backend marks redeemed and records `redeemed_by_admin_id`. UI shows confirmation. Whole flow takes ~5 seconds.

---

## 7. Mobile App (Flutter) — Screens

### 7.1 Splash → Auth Decision
- 1s splash → if access token valid → home. Else → phone entry.

### 7.2 Phone Entry
- Country code (default +54 AR locked in MVP).
- "Continuar" → request OTP.

### 7.3 OTP Entry
- 6-digit boxes, auto-advance, SMS autofill (Android) / WhatsApp paste.
- Resend after 60s countdown.
- On success: existing → home. New → registration.

### 7.4 Registration (new users)
- Name (required), last name, email (optional), birthday (optional but encouraged with copy "Para mandarte un regalo en tu cumple").
- Notification permission prompt right after — explain copy ("Te avisamos de eventos y de tus recompensas").

### 7.5 Home
Matches Image 4 mockup exactly:
- Greeting: "Hola, {first_name}"
- Big tier name in serif: e.g. "THE CLASSIC"
- "snailey walker rewards" subtitle
- Tier glass image
- Progress bar: `lifetime_points / next_tier.points_required`
- "TOTAL CONSUMIDO 12.345 / 20.000 pts"
- Below: hero card for nearest upcoming event or generic "DE LUNES A JUEVES — Happy Hour de 18hs a 22hs" if no event.
- Bottom tab bar: home / scanner / profile.

### 7.6 Scanner (center tab — gold circle)
- Full-screen camera with mobile_scanner.
- On detect → POST checkin → show success screen with table number, then return.
- Also handles: scanning own coupons (no-op + helpful message), unknown QR → "Este código no es válido".

### 7.7 Events List
- Scrollable list of upcoming events.
- Each card: hero image, title, day/time, "Ver más".

### 7.8 Event Detail
- Hero image, title, full description, location, datetime, optional "Comprar entradas" button if `ticket_url` set.

### 7.9 Profile
- Avatar (initials), name, phone, edit button.
- Niveles section (matches Images 1–3): scrollable list of all tiers, current one highlighted.
- "Mis cupones" → list of active coupons.
- Settings: notifications, language (only es_AR for now), logout.

### 7.10 Coupon Detail
- Big QR code, title, description, "Válido hasta {date}".
- Brightness boost while screen open.
- Once redeemed → grayed out + "Canjeado el {datetime}".

### 7.11 Push Notification Handlers
- Tap event push → opens event detail (deep link `snw://events/{id}`).
- Tap birthday push → opens coupon detail.
- Background notifications use Firebase BG handler.

---

## 8. Web — Admin + Landing

### 8.1 Landing (`/`)
- Hero with bar imagery, tagline, "Descargá la app" buttons (Play Store + App Store).
- Upcoming events grid (calls `GET /v1/events?upcoming=true` — needs a public-read endpoint or open-CORS proxy).
- Footer with address, hours, social links (Instagram @snaileywalker), contact email.
- All text in Spanish (Argentina). Mobile responsive.
- Deep link landing for `/c/{qr_token}` → if mobile, smart-banner to install app + "Abrí la app si ya la tenés instalada"; deep link `snw://checkin/{token}`.

### 8.2 Admin (`/admin`)

Protected routes via NextAuth → backend admin login.

Sidebar:
- Dashboard (KPIs: total customers, active customers last 30d, points outstanding, events this week, redemptions this month)
- Eventos
- Clientes
- Transacciones (registrar / listado)
- Niveles
- Cupones
- Mesas (lista + descarga PDF de QRs imprimibles)
- Validar cupón (camera scanner — works on mobile browser)
- Broadcasts (notificaciones manuales)
- Ajustes (settings page: points multiplier, notification timings, message templates with live preview)
- Administradores (superadmin only)

Each list page: search + filters + paginated table + "Crear nuevo" button. Each detail page: form with validation, save, delete with confirmation.

The settings page has a "Probar mensaje" button per template that sends a test push to a chosen admin's phone.

### 8.3 Image Upload

Admin selects image → frontend calls `POST /v1/admin/events/:id/upload-image` → backend returns presigned S3 PUT URL + final public URL → frontend uploads directly to S3 → on success, frontend PATCHes event with `hero_image_url`. Image transforms (thumbnail, resize) handled by a Lambda or by Cloudflare Image Resizing — for MVP, accept original and serve as-is, document this as Phase 2 optimization.

---

## 9. Notification Templates — Variable Reference

All templates support these variables (string interpolation, `{var_name}` syntax):

| Variable | Source |
|---|---|
| `{first_name}` | customer.first_name |
| `{tier_name}` | customer.tier.name |
| `{current_points}` | customer.current_points formatted with thousands sep |
| `{lifetime_points}` | customer.lifetime_points |
| `{points_to_next_tier}` | computed |
| `{event_title}` | event.title |
| `{event_starts_at}` | event.starts_at, formatted "Vie 9 May, 22:00" |
| `{event_time_short}` | "22:00" |
| `{event_location}` | event.location |
| `{coupon_expires_at}` | coupon.valid_until full |
| `{coupon_expires_short}` | "9 Jun" |
| `{coupon_title}` | coupon.title |

Sanitize input, max 1000 chars after interpolation, fail loudly if a referenced variable is null.

---

## 10. Security

- All secrets in env vars; sample `.env.example` committed without real values.
- bcrypt for OTP hashes (cost 10), argon2id for admin passwords.
- ES256 JWTs signed with private key in env, public key exposed via JWKS.
- Refresh tokens: random 32 bytes, stored as SHA-256 hash, rotated on refresh.
- Rate limits (Redis token bucket):
  - `request-otp`: 1/60s and 3/hour per phone
  - `verify-otp`: 5 attempts per code, then code burns
  - `checkins`: 60/min per customer
  - General API: 120/min per customer
  - Admin login: 5 fails → 15 min lock
- CORS: app uses no CORS (native), admin web restricted to `app.snaileywalker.com`, public events endpoint allows `*` GET.
- All admin actions on customers/transactions/coupons audit-logged to a `audit_log` table (out of detailed model above for brevity but include: admin_id, action, entity_type, entity_id, before_json, after_json, created_at).
- TLS everywhere via Caddy.
- Input validation: zod on web, struct tags + go-playground/validator on backend.
- SQL injection: sqlc-only; no string concat for queries.
- File uploads: validated MIME (jpeg/png/webp), max 5 MB, scanned filename, randomized server-side name.
- PII: phone and email considered PII. Birthday is sensitive. No SSN, no payment details collected ever. GDPR-style "delete my data" endpoint included: `DELETE /v1/me` soft-deletes customer and anonymizes records (replace name with "Cliente eliminado", null phone/email, keep tier/transactions for accounting).

---

## 11. Docker Compose (Development)

`ops/docker-compose.yml`:

Services:
- `postgres:16` with named volume
- `redis:7-alpine`
- `minio` (S3 dev) with default bucket `snw-images`
- `backend-api` (built from `backend/Dockerfile`, target `api`)
- `backend-worker` (same image, target `worker`)
- `web` (built from `web/Dockerfile`, runs `next dev` in dev profile, `next start` in prod profile)
- `caddy` (only in prod compose) reverse proxy with automatic TLS
- `mailpit` (dev SMTP catcher)

Healthchecks for postgres, redis, backend-api. `depends_on: condition: service_healthy`.

Single `.env` at repo root, sourced by compose.

`make dev` runs `docker compose up -d`, runs migrations, seeds tiers/admin/example data.

---

## 12. Seed Data

Run on first migration:

**Admin (superadmin):**
- email: `mariano@snaileywalker.com`, password: from env `SEED_ADMIN_PASSWORD`, role: `superadmin`. Force password change on first login.

**Tiers** (matching mockups exactly):
| Slug | Name | Points required | Sort |
|---|---|---|---|
| the-regular | The Regular | 5000 | 1 |
| the-classic | The Classic | 10000 | 2 |
| the-ritual | The Ritual | 20000 | 3 |
| the-house-legend | The House Legend | 30000 | 4 |
| the-inner-circle | The Inner Circle | 50000 | 5 |

Each with default benefits: `[{title:"5% OFF EN BEBIDAS", description:"Jueves y Viernes"}, {title:"ACCESO AL HAPPY HOUR", description:"15 minutos extendido"}]`. Description from mockups.

**Tables:** seed 15 tables numbered 1–15 with random qr_tokens.

**Settings:** all keys from §4 with defaults.

**Demo events:** 2 example events 7 and 14 days ahead with placeholder images (only in dev seed, not prod).

---

## 13. Build & Test Plan

### 13.1 Backend
- `go test ./...` — unit tests for tier recomputation, OTP, notification scheduling, point calculation, coupon validation.
- Integration tests against test postgres + redis using `testcontainers-go`.
- Coverage target: 70% for `internal/tiers`, `internal/notifications`, `internal/auth`.

### 13.2 Web
- Vitest for component logic.
- Playwright e2e: admin login → create event → publish → see notification job created.

### 13.3 Mobile
- Flutter widget tests for home, event detail, coupon detail.
- Integration test: mocked API → end-to-end login flow.
- Manual QA checklist (provided as separate doc once code is done).

### 13.4 CI
GitHub Actions workflows:
- `backend.yml`: lint (golangci-lint), test, build Docker image, push to GHCR on main.
- `web.yml`: lint, typecheck, build, push.
- `mobile.yml`: flutter analyze, flutter test, build APK + IPA artifacts on tag push.

---

## 14. Deploy Plan (Production)

1. Provision VPS (Hetzner CCX23 or similar, 4 vCPU / 16GB RAM / 80GB SSD).
2. Install Docker + Docker Compose.
3. Clone repo, copy `.env.production.example` to `.env`, fill secrets.
4. Configure DNS:
   - `snaileywalker.com` A → VPS
   - `www.snaileywalker.com` CNAME → snaileywalker.com
   - `app.snaileywalker.com` A → VPS
   - `api.snaileywalker.com` A → VPS
5. Run `docker compose -f docker-compose.prod.yml up -d`. Caddy auto-provisions TLS.
6. Run migrations: `docker compose exec backend-api /app/migrate up`.
7. Run seed (admin only, no demo data): `docker compose exec backend-api /app/seed --prod`.
8. Verify endpoints, test OTP flow, deploy mobile builds to internal testing track on Play Store + TestFlight.
9. WhatsApp Business API: register Meta Business account, verify domain, submit template `login_otp`, wait approval, set env `WA_PHONE_NUMBER_ID` and `WA_ACCESS_TOKEN`.
10. FCM: create Firebase project, add Android + iOS apps, drop `google-services.json` and `GoogleService-Info.plist` into Flutter app, set `FCM_SERVER_KEY` in backend env.
11. S3/R2: create bucket, set lifecycle policy (no auto-deletion in MVP), set CORS for direct upload from admin web origin.
12. Backups: nightly `pg_dump` to S3 via cron, 30-day retention.

---

## 15. Open Questions / Decisions Deferred

These are intentionally not blocking the build but flagged for product input during/after Phase 1:

1. **iOS push entitlements & Apple Developer account:** $99/year, needs Mariano's Apple ID. Antigravity flags when ready.
2. **Play Store account:** $25 one-time. Same.
3. **WhatsApp Business API account verification:** 1–2 days, needs business documentation.
4. **Initial table count and numbering scheme:** seed assumes 15. Confirm with Snailey Walker staff.
5. **Branding assets:** logo files, brand colors (mockups suggest dark theme + gold/amber accent `#C9A96E` ish), tier glass illustrations from mockups need to be exported as PNG with transparent background. Antigravity to use placeholders if not provided and flag.
6. **Spanish copy review:** all user-facing strings in `mobile/lib/core/i18n/es_AR.arb` and `web/messages/es-AR.json` for Mariano to review/tweak before launch.

---

## 16. Phase 2 Roadmap (post-MVP, documented for context)

- POS integration: build a small "ticket entry" mobile view for waiters (Flutter same codebase, role-gated), or adapter for a chosen POS once selected.
- Coupon redemption flow with point-based rewards (spend X points → coupon).
- Customer dashboard: consumption history graph, favorite drinks.
- Analytics dashboard for admin: revenue/customer cohort, retention curves.
- Multi-venue support (foreign keys already imply single venue; add `venues` table when needed).

---

## 17. Phase 3 Roadmap

- Consumption pattern engine: `customer_preferences` table populated by SQL aggregation over transactions+items (requires POS to send line items, not just totals).
- Inactivity campaigns: customer hasn't checked in for N days AND tier ≥ X → auto-issue "vení esta semana, te invitamos un X" coupon.
- Segmented push: target customers by inferred preferences.
- Referral program.
- Reservations integration.

---

## Appendix A — Environment Variables (sample)

```env
# Backend
DATABASE_URL=postgres://snw:snw@postgres:5432/snw?sslmode=disable
REDIS_URL=redis://redis:6379
JWT_PRIVATE_KEY_PATH=/secrets/jwt_es256_private.pem
JWT_PUBLIC_KEY_PATH=/secrets/jwt_es256_public.pem
JWT_ISSUER=snaileywalker-api
ACCESS_TOKEN_TTL=15m
REFRESH_TOKEN_TTL=720h
S3_ENDPOINT=http://minio:9000
S3_BUCKET=snw-images
S3_ACCESS_KEY=...
S3_SECRET_KEY=...
S3_PUBLIC_URL=http://localhost:9000/snw-images
WA_PHONE_NUMBER_ID=
WA_ACCESS_TOKEN=
WA_OTP_TEMPLATE_NAME=login_otp
USE_WHATSAPP_OTP=false  # toggle on once template approved
FCM_PROJECT_ID=
FCM_CREDENTIALS_JSON_PATH=/secrets/fcm-sa.json
RESEND_API_KEY=  # email fallback
SEED_ADMIN_EMAIL=mariano@snaileywalker.com
SEED_ADMIN_PASSWORD=ChangeMe!
APP_TIMEZONE=America/Argentina/Buenos_Aires

# Web
NEXT_PUBLIC_API_BASE=https://api.snaileywalker.com
NEXTAUTH_SECRET=
NEXTAUTH_URL=https://app.snaileywalker.com

# Mobile (compile-time via --dart-define)
API_BASE=https://api.snaileywalker.com
DEEP_LINK_SCHEME=snw
```

---

## Appendix B — Acceptance Criteria for MVP "Done"

The MVP is considered complete when **all** of the following pass on a clean staging deployment:

1. A new customer can install the Flutter app, register with phone+OTP via WhatsApp, see "no tier yet" home, scan a table QR, see check-in confirmed, and see visit count incremented.
2. An admin can log in, create an event with image, publish it, and verify two `notification_jobs` rows exist for 24h and 3h offsets.
3. The worker, when system clock is advanced (or jobs back-dated), processes the event_24h job and FCM successfully delivers a push to a test device with the templated message.
4. An admin can register a manual transaction of 12,345 ARS for a customer; that customer's points and tier update correctly, and "THE CLASSIC" tier appears on home if lifetime_points crosses 10,000.
5. The birthday cron, when forced to run, creates a coupon and sends the birthday push; the customer can open the coupon, show its QR; an admin can scan it from `/admin/validate` and mark it redeemed.
6. The landing page at `snaileywalker.com` shows upcoming published events and the install buttons.
7. All settings — points multiplier, notification timings, message templates — can be edited in admin and take effect on the next event publish or transaction.
8. All customer-facing copy renders in Argentine Spanish without missing keys.
9. End-to-end deploy via `docker compose -f docker-compose.prod.yml up -d` on a fresh VPS with TLS works from clone to live in under 30 minutes (documented in README).

---

**End of specification.**
