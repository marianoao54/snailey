# Agent State — Snailey Walker Rewards

> Living memory across sessions. Read on cold start. Update at end of each task.
> Format: keep it terse — bullets, dates, statuses. No prose.
>
> **Path canónico:** `.agent/state.md` en la raíz del repo. **No crear copias en otras ubicaciones.**

---

## Project

- **Name:** Snailey Walker Rewards
- **Owner:** Mariano
- **Spec:** `SNAILEY_WALKER_REWARDS_SPEC.md`
- **Operating manual:** `CLAUDE.md`
- **Repo root:** `C:\Dev\snailey\` (this file lives at `.agent/state.md`)

---

## Current Phase

**Saneamiento crítico post-audit del backend** (completado audit 2026-05-06).

- ✅ B1 cerrado (customers admin: módulo backend + frontend)
- ✅ Audit completo del backend ejecutado y reportado
- ✅ P1.1: JWT private key persistente (commit `0c1a232`)
- ✅ P1.2: `POST /v1/auth/refresh` real con rotación y detección de reuso
- ✅ P1.3: Events schema completo (spec §4) + `GET /v1/events/:id` (TD-003 + TD-006 + Q2)
- ✅ P1.4: Publish/unpublish endpoints + broadcast notification jobs (TD-004 + TD-109 + TD-113 parcial)
- ✅ B1c: UX terminations — 3 fixes (event rows clickable, customer combobox, validate camera+manual)
- ✅ B2: Cupones admin UI + Mesas admin CRUD + PDF sticker generator (33 mesas reales)
- ⏳ Resolver 3 "Dudas del Spec" restantes (Q1, Q3, Q4)

**Strategic context:** sin presión de tiempo. Trabajamos metódicamente, un item del audit por turno, con verificación entre cada uno.

---

## Last Successful Build

- **Backend:** ✅ `go build ./...` clean, `go test ./...` all pass (auth, checkins, customers, notifications, tiers)
- **Web:** ✅ `pnpm build` ok, Docker rebuild + deploy exitoso
- **Mobile:** ⚠️ no auditado en clone limpio aún
- **Date:** 2026-05-06

---

## M0 Acceptance Checklist (consolidado)

- [x] Repo layout creado per spec §3
- [x] `docker-compose.yml` boots: postgres + redis + minio + mailpit healthy
- [x] `backend/cmd/api/main.go` returns `{"status":"ok"}` on `GET /health`
- [x] `backend/cmd/worker/main.go` logs heartbeat every 60s
- [x] `web/` Next.js boots
- [x] `mobile/` Flutter app boots
- [x] Goose migrations table exists
- [x] sqlc configured, `make generate` runs clean
- [x] CI workflows: backend.yml, web.yml, mobile.yml committed
- [x] `make dev` brings full stack up
- [x] `.env.example` committed, `.env` gitignored
- [x] **2026-05-06:** Repo inicializado con git por Mariano. Initial commit: 188 archivos / 14.646 líneas.

---

## Open BLOCKERs

| # | Topic | Estado | Notas |
|---|---|---|---|
| 1 | Apple Developer account ($99/yr) | 🟡 EN PROGRESO | Mariano va a usar cuenta de su empresa. Pendiente verificar conflicto IP/branding |
| 2 | Google Play Console ($25 once) | 🟡 EN PROGRESO | Idem cuenta de empresa |
| 3 | Meta WhatsApp Business API verification | 🔴 NO INICIADO | Mariano necesita arrancar (proceso lento, días/semanas) |
| 4 | Brand assets: tier glass PNGs | ✅ RESUELTO | Mariano generó con Nano Banana, en `web/public/images/tiers/` |
| 5 | Real table count + numbering del bar | 🔴 PENDIENTE | Esperando confirmación de Mariano sobre layout real |

**Default behavior while blocked:** keep building con placeholders + dev-mode fallbacks. No bloquear progreso de items unrelated.

---

## Decisions Log

### Decisiones técnicas iniciales (Core)

| Date | Decision | Rationale |
|---|---|---|
| 2026-05-05 | Flutter para mobile (no React Native ni native) | Reuso conocimiento FacePay; un codebase; suficiente para UX no-game |
| 2026-05-05 | Go + chi + sqlc + goose para backend | Consistente con NextGen Crypto stack; type-safe DB access |
| 2026-05-05 | Manual transaction entry desde admin (no POS) para MVP | No POS existe aún; endpoint stub `/v1/integrations/pos/transactions` para Phase 2 |
| 2026-05-05 | WhatsApp Business Cloud API para OTP, email fallback | Más barato y confiable que SMS en AR |
| 2026-05-05 | 1 ARS = 1 punto default, configurable en settings | Modelo mental simple; admin puede ajustar |
| 2026-05-05 | Single-VPS Docker Compose deploy inicial | Suficiente para escala de un bar; ready a migrar si crece |

### Build & dependency pinning

- **[2026-05-05]** Firebase Admin SDK Go fijado a v4.15.0. La v4.16.0+ subió min Go a 1.22+ pero deps transitivas (`cloud.google.com/go/auth`) exigen Go ≥ 1.25. v4.15.0 declara `go 1.21` y usa `cloud.google.com/go v0.112.1` sin `cloud.google.com/go/auth`. Mantenido compatible con Go 1.22.
- **[2026-05-05]** Deps Go directas downgradeadas para mantener Go 1.22: `go-playground/validator v10.30.2 → v10.22.0`, `rs/zerolog v1.35.1 → v1.33.0`, `golang-jwt/jwt/v5 v5.3.1 → v5.2.1`, `lib/pq v1.12.3 → v1.10.9`. Semver-compatible, no afectan API pública.
- **[2026-05-05]** Next.js web build en Docker: error "Cannot find module next/dist/bin/next" causado por pnpm v10.33.3 bloqueando postinstall scripts de `@swc/core`. Fix: `web/.npmrc` con `onlyBuiltDependencies=@swc/core,sharp,@parcel/watcher`. Creado `web/.dockerignore` (redujo context de ~400MB a ~2MB).
- **[2026-05-05]** Flutter 3.41.9 y pnpm 10.33.3 instalados. Placeholders reemplazados con CLI scaffolds oficiales (Next.js 15+ con Tailwind v4, Flutter).

### Refactor de URLs admin (Fase A — 2026-05-06)

- **[2026-05-06]** Refactor URLs admin a `/admin/*` consistente con spec §8.2. Login en route group `(auth)` separado para evitar que sidebar lo envuelva. Páginas admin bajo `(admin)/admin/`. Dashboard queda en `/dashboard` sin prefijo. Redirects en `next.config.ts` para URLs viejas.
- **[2026-05-06]** Scanner eliminado. `(admin)/scanner/page.tsx` era duplicado funcional de `admin/validate/page.tsx`. Mantenido solo `/admin/validate`.

### Fixes de Fase A (2026-05-06)

- **[2026-05-06]** Bug introducido durante refactor URLs: fetches SSR en events/transactions/tiers usaban `NEXT_PUBLIC_API_URL` (localhost) inalcanzable desde contenedor web en Docker. Fix: usar `INTERNAL_API_URL || NEXT_PUBLIC_API_URL || localhost` (mismo patrón que NextAuth route.ts). Las páginas events/transactions/tiers SÍ existían con contenido real antes del refactor.
- **[2026-05-06]** Bug Go nil slice → JSON null: backend Go devuelve `null` (no `[]`) cuando no hay registros. Frontend hacía `.map()` sobre `null` → TypeError. Fix: `const data = await res.json(); return data ?? [];` en las 3 funciones fetch.
- **[2026-05-06]** `getServerSession()` sin `authOptions`: 4 páginas server-side (dashboard, events, transactions, tiers) llamaban sin pasar config, causando `session.accessToken === undefined`. Fix: extraer `authOptions` a `web/lib/auth.ts` y pasar `getServerSession(authOptions)`.

### Fase B1a — Backend customers (2026-05-06)

- **[2026-05-06]** Módulo `internal/customers/` admin **nunca se construyó en MVP previo** (declarado completo pero no estaba). Construido en B1a junto con bugfix de ruta duplicada /coupons/coupons. Spec §5.3 ahora cumplido en backend. 8 endpoints: GET list (search+filter), GET detail, POST create, PATCH update, POST adjust-points (con audit log), GET transactions/checkins/coupons por customer.
- **[2026-05-06]** Bugfix ruta duplicada de cupones: `RegisterAdminRoutes` definía `r.Post("/coupons",...)` pero ya estaba montado bajo `r.Route("/coupons",...)`. Resultado: `POST /v1/admin/coupons/coupons`. Fix: cambiar a `r.Post("/",...)`. Verificado con curl.

### Fase B1.5 — Audit de seguridad (2026-05-06)

- **[2026-05-06]** Audit de 28 rutas admin completo. Detectada 1 ruta vulnerable: checkins handler registraba 4 rutas admin de tables (`/admin/tables`) bajo `RegisterRoutes` en `/v1` level, bypass del grupo protegido `AuthMiddleware+RequireAdmin`. Fix: mover a `RegisterAdminRoutes` y registrar bajo grupo admin en main.go.
- **[2026-05-06]** Creado middleware `RequireSuperAdmin` (role check). 7 tests de seguridad agregados y pasando.
- **[2026-05-06]** `RequireSuperAdmin` aplicado a `DELETE /v1/admin/tiers/{id}` per spec §5.3 (only superadmin puede delete tiers).

### Fase B1b — Frontend customers (2026-05-06)

- **[2026-05-06]** B1b: Frontend Clientes completado. 3 pantallas: lista con search/filter, perfil con 4 tabs (datos, transacciones, check-ins, cupones), formulario de creación. API proxy routes en `/api/customers` y `/api/coupons` para evitar CORS en client-side. Dependencias: `date-fns`, `sonner`. Toaster agregado al admin layout.
- **[2026-05-06]** Fix triple en B1b cierre: (1) Content-Type header en `RespondJSON` ahora incluye `charset=utf-8` (bug venía desde commit b51926a, día 1). (2) Creado paquete `internal/nulls` con `NullString/NullTime/NullUUID` que serializan a JSON como valor directo o null. `sqlc.yaml` configurado con overrides. Convenience constructors. 28 archivos migrados. (3) Breadcrumb en layout.tsx detecta UUIDs y muestra "Detalle". (4) Datos corruptos corregidos manualmente (Ana María García, Carlos López). Commit: `6063a9f`.

### Repo & infra

- **[2026-05-06]** Repo inicializado con git por Mariano. Workflow ahora incluye commits incrementales por feature con Conventional Commits. Initial commit: 188 archivos / 14.646 líneas. `.gitignore` protegiendo node_modules, builds, .env, secretos. **No pusheado a GitHub aún** (decisión consciente, viene después).
- **[2026-05-06]** **P1.1 RESUELTO: JWT private key persistente.** Antes: key ES256 se generaba en memoria en cada arranque, invalidando todos los tokens. Ahora: (1) Producción: lee PEM de `JWT_PRIVATE_KEY_PATH` env. (2) Dev: auto-genera y persiste a `secrets/jwt_es256_private.pem` en primer arranque, reutiliza en siguientes. Docker compose monta `secrets/` volume. Verificado: token emitido → restart backend → token sigue válido. `DEPLOY_README.md` actualizado. Commit: `0c1a232`.
- **[2026-05-06]** **P1.2 RESUELTO: Refresh token real con rotación y detección de reuso.** (1) Migration `007_refresh_tokens.sql`: tabla con SHA-256 hash, CHECK constraint (exactly one subject), partial indexes. (2) Queries sqlc: `RotateRefreshToken` usa `:execrows` para detección de race condition via `rowsAffected`. (3) Endpoint `/refresh` movido a ruta pública (no requiere JWT). (4) Flujo: login/register/verify-otp ahora persisten refresh token hashed → refresh rota old+crea new → reuso de token revocado dispara `RevokeAll` (token theft detection). Race concurrent: `rowsAffected==0` devuelve 401 sin false-positive de robo. (5) Worker cleanup diario a las 04:00 ART. (6) TTL configurable via `REFRESH_TOKEN_TTL` env (default 720h=30d). Verificado E2E: login→refresh→reuse detected. **TD-001 y TD-002 resueltos.**

### Audit completo del backend (2026-05-06)

- **[2026-05-06]** Audit READ-ONLY completo del backend ejecutado. Hallazgos categorizados en P1 (crítico, ~7 turnos), P2 (importante, ~12 turnos), P3 (post-MVP, ~20 turnos). Decisión estratégica: trabajar metódicamente, un item por turno con verificación entre cada uno, sin apuro de tiempo.
- **[2026-05-06]** State files consolidados por Mariano. Existían 3 archivos `state.md` con info parcial cada uno (raíz, .agent/, web/.agent/). Consolidados en `.agent/state.md` único. Regla agregada a CLAUDE.md §7: el único state.md es `.agent/state.md` en raíz, no crear copias.
- **[2026-05-06]** **P1.3 RESUELTO: Events schema completo + customer endpoints.** (1) Migration `008_events_schema_complete.sql`: rename `date`→`starts_at`, `image_url`→`hero_image_url`, add 7 columnas (is_published, ends_at, location, ticket_url, send_24h/3h_notification, custom_notification_message), drop `required_tier_id`. (2) Queries: GetPublishedEvents, GetPublishedEventByID, UpdateEvent con `sqlc.narg` para partial updates. (3) Handler separado customer/admin: customer solo ve published (404 para unpublished), admin ve todo. (4) Ruta `GET /v1/events/{id}` registrada en public routes. (5) Web frontend actualizado: events list muestra starts_at + is_published badge, form de creación con starts_at/ends_at/location/ticket_url. **TD-003, TD-006, Q2 resueltos.**
- **[2026-05-07]** **P1.4 RESUELTO: Publish/unpublish + broadcast notification jobs.** Decisiones arquitectónicas: (1) Reemplazadas 3 columnas booleanas/texto por `notification_schedules JSONB` — permite N recordatorios por evento con custom_message por offset. (2) Broadcast jobs (`target_type='all_customers'`) en vez de fan-out al publicar — evita N×M rows, respeta timing de registros nuevos, y permite opt-out futuro. (3) Placeholders `{title}` y `{location}` en custom_message vía `strings.ReplaceAll` en worker. (4) Batch loading de customers en worker con `GetCustomersByIDs(ANY($1::uuid[]))` para evitar N+1. (5) Audit log real via `CreateAuditLog` (no zerolog). (6) CORS middleware agregado (TD-109). **TD-004, TD-109, TD-113 (parcial) resueltos.**
- **[2026-05-07]** **P1.4 cierre: auto-regeneración de jobs al editar evento publicado.** (1) UpdateEvent handler ahora detecta si el evento está publicado y automáticamente cancela pending jobs + crea nuevos basados en schedules actualizados, todo en una transacción. (2) PATCH con `is_published` bloqueado — debe usar `/publish` o `/unpublish`. (3) Worker usa `MarkJobCompletedIfPending` / `MarkJobFailedIfPending` (UPDATE condicional) para manejar race condition con admin editando mientras worker procesa. (4) Validación: no se permite cambiar `starts_at` a fecha pasada en evento publicado.
- **[2026-05-07]** **P1.5 RESUELTO: Notification templates desde settings (TD-007 + TD-008).** (1) Template engine (`templates.go`) con `RenderTemplate` y 7 placeholders: `{title}`, `{location}`, `{date}`, `{time}`, `{first_name}`, `{coupon_value}`, `{validity_days}`. (2) Settings cache (`cache.go`) con TTL 60s — worker lee templates y birthday config desde cache en vez de DB per-job. (3) `BuildNotificationBody` ahora es método de Service, selecciona template por rango (>=24h: far, >=3h: near, >=1h: imminent, <1h: starting). (4) Birthday cron lee `birthday_coupon_validity_days` y `birthday_coupon_value` desde cache en vez de hardcoded `15` y `5000`. (5) Seed script usa `ON CONFLICT DO NOTHING` para defaults → no sobreescribe customizaciones. (6) Handler de settings valida placeholders por tipo de template (400 si usás `{first_name}` en evento, `{title}` en birthday). (7) Frontend: sección "Plantillas de notificaciones" con 5 textareas + char counters + sección "Cupón de cumpleaños" con días validez + valor. (8) Query `GetCustomersWithBirthdayToday` ahora incluye `first_name` para personalización de push. **TD-007, TD-008 resueltos.**
- **[2026-05-07]** **P1.6 RESUELTO: PATCH /v1/me + Flutter edit profile (TD-005).** (1) Handler `UpdateMe` en auth package: payload con 4 campos opcionales via punteros (`*string`), silenciosamente ignora campos no editables (phone, points, tier). (2) Query `UpdateCustomerProfile` con `sqlc.narg` para partial updates NULL-safe. (3) Validaciones: first_name/last_name 1-100 chars, email via `net/mail`, birthday 18-100 años. (4) Response filtrada `UpdateMeResponse` sin `current_points`, `tier_id`, `fcm_token`. (5) Audit log con `fields_changed` array (sin valores por privacidad). (6) Flutter: `edit_profile_screen.dart` con date picker, phone disabled con 🔒, inline validation, change detection (botón disabled si no hay cambios). (7) Ruta `/profile/edit` registrada en router, botón editar en AppBar + lista de profile_screen. (8) API method `updateProfile` añadido a retrofit ApiClient. **TD-005 resuelto.**
- **[2026-05-07]** **🎯 SANEAMIENTO P1 DEL AUDIT COMPLETO.** Items resueltos: TD-001/TD-002/TD-003/TD-004/TD-005/TD-006/TD-007/TD-008. Bonus resueltos: TD-109 (CORS), Q2 (required_tier_id), Q4 (birthday push hardcoded). TDs nuevos creados durante saneamiento: TD-009, TD-010, TD-011, TD-012, TD-223, TD-224, TD-225, TD-226, TD-228, TD-229. Próximo: items P2 del audit o decisión estratégica de Mariano.
- **[2026-05-07]** **P2.1 RESUELTO: Mobile sanity check + saneamiento (TD-230).** (1) `flutter_localizations` agregado a pubspec — resuelve 8 errores de análisis en l10n. (2) MaterialApp ahora conecta delegates + `locale: 'es'`. (3) Deprecated `setScreenBrightness`/`resetScreenBrightness` migrados a `setApplicationScreenBrightness`/`resetApplicationScreenBrightness`. (4) `unnecessary_underscores` lint fix en coupons_screen.dart. (5) `flutter_secure_storage` 10.0.0→10.1.0 (minor). (6) Flutter analyze: **0 issues** (era 12). (7) Tests: 11 pasando (era 0 funcionales). Nuevos: api_client_test (3), phone_screen_test (3), edit_profile_screen_test (3), widget_test (1 reescrito), fcm_test (1 existente). (8) README.md con setup, tests, FCM docs. (9) **HALLAZGO CRÍTICO**: Firebase nunca fue configurado — no hay `google-services.json`, no hay `Firebase.initializeApp()` en main.dart, Google Services plugin no aplicado en build.gradle.kts. Push notifications no funcionan. Registrado como TD-232 (soft-launch blocker). **TD-230 resuelto.**
- **[2026-05-07]** **B1c RESUELTO: 3 UX terminations pendientes desde audit.** (1) Event rows clickable: extraído `EventRowsClient` client component con `onClick` + `router.push` en toda la fila, `stopPropagation` en PublishButton. Pantalla detalle `/admin/events/[id]` ya existía completa. (2) Customer combobox en `/admin/transactions/new`: reemplazado UUID input crudo por `CustomerCombobox` con debounce 300ms, mínimo 2 chars, max 10 resultados, búsqueda via API proxy existente `/api/customers?search=`. Toast feedback en submit. Sin dependencias nuevas (no cmdk/shadcn). (3) Validate page reescrita: corregido endpoint de `/v1/admin/validate` (no existía) a `/v1/admin/coupons/validate` (real). Agregado toggle cámara/manual, dynamic import de html5-qrcode, state machine (idle→scanning→result/error), fallback manual para input de código, detalle de cupón en resultado exitoso, cleanup de cámara en unmount. **TD-105 confirmado: validate+redeem unificados, scan redime directamente.**
- **[2026-05-07]** **B2 RESUELTO: Cupones admin UI + Mesas admin CRUD + PDF sticker generator.** BACKEND: (1) Agregados 3 nuevos endpoints admin coupons: `GET /v1/admin/coupons` (con filtros status+customer_id via sqlc.narg), `GET /v1/admin/coupons/:id`, `POST /v1/admin/coupons/:id/redeem` (canje manual por ID). (2) Migration 011: columna `zone TEXT` en tables + unique index en `name`. (3) `CreateTable`/`UpdateTable` actualizados para zone. (4) Endpoint `GET /v1/admin/tables/qr-stickers.pdf` genera PDF A4 con stickers 2x2 por página usando `gofpdf` + `go-qrcode`. (5) Seed actualizado con 33 mesas reales: 4 Afuera + 10 Barra + 19 Salón, vía `UpsertTableByName` (ON CONFLICT DO UPDATE zone). FRONTEND: (6) `/admin/coupons`: lista con filtros estado + cliente (reutiliza CustomerCombobox), click navega a detalle. (7) `/admin/coupons/[id]`: info card, QR grande, link a perfil cliente, botón canje manual con confirmación. (8) `/admin/tables`: CRUD completo con modales, filtro zona, delete inline confirm, contador, botón PDF stickers. (9) Proxies: `/api/coupons` (GET/POST), `/api/tables` (GET/POST/PUT/DELETE + PDF passthrough). DEPS: +gofpdf, +go-qrcode en go.mod. **0 errores en go build, pnpm build, go test.**

---

## TECH_DEBT (deuda técnica activa)

### Crítica — del audit del backend

| # | Item | Prioridad | Origen | Notas |
|---|---|---|---|---|
| TD-001 | ~~`POST /v1/auth/refresh` es stub~~ | ✅ RESUELTO | Audit | P1.2: implementación completa con rotación |
| TD-002 | ~~Refresh tokens no se almacenan hashed ni se rotan~~ | ✅ RESUELTO | Audit + spec §10 | P1.2: SHA-256 hash + rotation + reuse detection |
| TD-003 | ~~Eventos: tabla diverge del spec §4~~ | ✅ RESUELTO | Audit | P1.3: migration 008 alineó schema completo |
| TD-004 | ~~`POST /events/:id/publish` no existe~~ | ✅ RESUELTO | Audit | P1.4: publish/unpublish + broadcast jobs + audit log |
| TD-005 | `PATCH /v1/me` no existe (customer profile edit) | ALTA | Audit | App móvil necesita edit de profile |
| TD-006 | ~~`GET /v1/events/:id` ruta no registrada~~ | ✅ RESUELTO | Audit | P1.3: registrada en public + admin routes |
| TD-007 | Notification templates hardcoded en Go, no usan settings | ALTA | Audit + spec §6.3 | Admin no puede personalizar mensajes |
| TD-008 | Birthday coupon validity hardcoded 15 días en worker | ALTA | Audit | Spec dice leer `birthday_coupon_validity_days` de settings |

### Importante — operación a mediano plazo

| # | Item | Prioridad | Origen | Notas |
|---|---|---|---|---|
| TD-101 | Sin rate limiting en ningún endpoint (OTP, admin login, general) | MEDIA | Audit + spec §10 | OTP endpoint abusable |
| TD-102 | Worker sin Redis distributed lock | MEDIA | Audit + spec §6.3 | Si hay 2 workers, procesan jobs duplicados |
| TD-103 | `POST /v1/admin/broadcasts` no existe | MEDIA | Audit + spec §5.3 | Notificaciones manuales |
| TD-104 | Coupons table diverge spec — faltan `code`, `title`, `description`, `valid_from`, `redeemed_by_admin_id` | MEDIA | Audit | Sin title, cupón no tiene nombre visible |
| TD-105 | Validate y redeem de coupons unificados; spec los separa | MEDIA | Audit + spec §6.5 | Staff necesita preview antes de canjear |
| TD-106 | `GET /v1/admin/tables/:id/qr.pdf` no existe | MEDIA | Audit | PDF printable para mesas físicas |
| TD-107 | Módulo `internal/admins/` no existe (CRUD admins) | MEDIA | Audit + B1.5 | Spec §8.2 define pantalla "Administradores (superadmin only)". Mientras no exista, gestión via SQL crudo o seed. Cuando se implemente, todas las rutas con `RequireSuperAdmin` |
| TD-108 | Audit log incompleto: solo registra adjust-points en customers | MEDIA | Audit + spec §10 | Spec dice todas las mutaciones admin |
| TD-109 | ~~Sin CORS middleware~~ | ✅ RESUELTO | Audit + spec §10 | go-chi/cors agregado en P1.4 |
| TD-110 | Admin passwords con bcrypt en lugar de argon2id | MEDIA | Audit + spec §10 | Spec §4 dice argon2id |
| TD-111 | Checkins idempotencia por handler, no por unique partial index en DB | MEDIA | Audit + spec §4 | Constraint a nivel DB es la red de seguridad |
| TD-112 | Mobile: pantallas Events List, Event Detail, Splash, Coupon Detail no existen | MEDIA | Audit + spec §7 | Ver §7.7, §7.8, §7.1, §7.10 |
| TD-113 | `notification_jobs` schema diverge spec — ~~faltan `target_type`, `event_id`~~. Faltan `attempts`, `processed_at` | MEDIA | Audit | Parcialmente resuelto en P1.4: `event_id` y `target_type` agregados. Resta retry logic |
| TD-114 | `coupon_issued` job type creado por `AdminIssueCoupon` pero worker no lo procesa — **falla silenciosamente** | MEDIA | Audit | Probable que push de cupón de cumple no llegue |

### Menor — post-MVP

| # | Item | Prioridad | Origen |
|---|---|---|---|
| TD-201 | Storage module / S3-MinIO presigned URLs no existen | BAJA | Audit + spec §8.3 |
| TD-202 | `DELETE /v1/me` (GDPR) no existe | BAJA | Audit + spec §10 |
| TD-203 | `DELETE /v1/admin/transactions/:id` (reversa, superadmin) no existe | BAJA | Audit + spec §5.3 |
| TD-204 | `POST /v1/admin/tiers/recompute-all` no existe | BAJA | Audit |
| TD-205 | POS stub endpoint `/v1/integrations/pos/transactions` (debería devolver 501) no existe | BAJA | Audit + spec §5.3 |
| TD-206 | FCM envía 1 a 1, no batch 500. No remueve tokens inválidos | BAJA | Audit + spec §6.3 |
| TD-207 | WhatsApp OTP real no implementado (es stub que loguea) | BAJA | Audit | Mientras tanto, fallback email |
| TD-208 | Tests coverage < 70% en paquetes core (auth 37.8%, tiers 37.9%, notifications 15.6%, checkins 1.4%, customers 32.8%, events/transactions/coupons/settings/scanner 0%) | BAJA-MEDIA | Audit + spec §13 | Approach correcto: testcontainers-go, no go-sqlmock |
| TD-209 | Tests no migrados a `testcontainers-go` (todos usan `go-sqlmock`) | BAJA | Spec §13 |
| TD-210 | Mobile: Profile edit, push deep links | BAJA | Audit |
| TD-211 | Landing page incompleta | BAJA | Audit |
| TD-212 | Input validation con `go-playground/validator` solo en algunos handlers (events, tiers, transactions no usan) | BAJA | Audit |
| TD-213 | JWKS endpoint en `/v1/auth/.well-known/jwks.json` (spec dice raíz `/.well-known/`) | BAJA | Audit |
| TD-214 | Settings sin seed de keys default | BAJA | Audit |
| TD-215 | Worker falla al conectar a DB usando `localhost:5432` en vez de host `postgres` (Docker) | BAJA | Histórico | Requiere revisión de parseo `DB_URL` en `cmd/worker/main.go` |
| TD-216 | Migraciones no se auto-ejecutan al arrancar el stack (requiere init-container o entrypoint script) | BAJA | Histórico |
| TD-217 | Tiers seeding no se ejecuta automáticamente (binario `seed` no incluido en Dockerfile backend) | BAJA | Histórico |
| TD-218 | `backend/cmd/genhash/main.go` es utilidad temporal — eliminar cuando no se necesite | BAJA | Histórico |
| TD-219 | Flutter L10n: strings hardcodeados en widgets, no usan `AppLocalizations.of(context)` | BAJA | Histórico + audit |
| TD-220 | Revisar trimestralmente vulnerabilidades en Firebase Admin SDK Go v4.15.0 y deps GCP pinneadas | BAJA | Mantenimiento |
| TD-221 | Revisar `apple-app-site-association` y `assetlinks.json` con valores reales (placeholders Apple Team ID + Android SHA-256) | BAJA | BLOCKERs 1-2 |
| TD-222 | Refresh token flow sin tests automatizados. Verificado E2E con curl pero sin cobertura en CI. `Refresh()` handler, detección de reuso, y rotación concurrente pueden romperse sin que tests existentes lo detecten. Solución correcta: incluir en migración a testcontainers-go (TD-209) con prioridad alta dentro de ese scope. Riesgo: kickeo de usuarios legítimos por bugs no detectados en producción | MEDIA-ALTA | P1.2 | Depende de TD-209 |
| TD-223 | Visibilidad de eventos en customer feed: actualmente eventos visibles 24hs post starts_at. Decisión por defecto, validar con datos reales después de soft-launch. Alternativas: hasta ends_at si existe, hasta 06:00 del día siguiente | BAJA | P1.4 |
| TD-224 | Customer notification preferences (opt-in/opt-out por categoría: events, broadcasts, birthday). Importante antes de soft-launch para no generar unsubscribes | MEDIA | P1.4 |
| TD-225 | Validación shape de notification_schedules a nivel DB (CHECK con función plpgsql). Hoy se valida solo en Go. Bajo riesgo pero formaliza el contrato | BAJA | P1.4 |
| TD-226 | Publish/unpublish/regeneration handlers sin tests de integración con DB (publish flow, job creation, cancel, auto-regeneration on edit). Validaciones y BuildNotificationBody tienen unit tests. Incluir en TD-209 (testcontainers-go) | MEDIA | P1.4 | Depende de TD-209 |
| TD-228 | Race condition entre admin editando evento publicado y worker procesando jobs. Mitigado con UPDATE condicional (`MarkJobCompletedIfPending`/`MarkJobFailedIfPending`). En el worst case, se mandan algunos pushes parciales y el admin ve el job cancelado en logs. Solución completa requeriría LOCK pesimista o reservation pattern. Bajo riesgo: probabilidad baja, impacto menor | BAJA | P1.4 | Atacar solo si aparece en producción |
| TD-229 | Cache de settings con TTL 60s — cambios de templates pueden tardar hasta 60s en aplicarse en el worker. Si en producción aparece como problema, migrar a pub/sub via Redis (la infra Redis ya existe en el stack). Decision: TTL corto suficiente para Snailey Walker | BAJA | P1.5 | Solo si aparece en producción |
| TD-230 | ~~Mobile test infrastructure: no widget/unit tests, pre-existing l10n analysis errors~~ | ~~MEDIA~~ | P2.1 | **RESUELTO** — flutter analyze 0 issues, 11 tests pasando, README creado |
| TD-231 | PATCH /v1/me no permite cambiar `phone` — requiere flujo separado de OTP verification. Implementar cuando haya caso de uso real | BAJA | P1.6 | Producto decide |
| TD-232 | **SOFT-LAUNCH BLOCKER**: Firebase project nunca configurado para la app móvil. No hay `google-services.json`, no hay `Firebase.initializeApp()` en main.dart, plugin Google Services no aplicado en `build.gradle.kts`. Push notifications completamente rotas. Requiere: (1) crear Firebase project, (2) registrar app Android, (3) descargar config, (4) aplicar plugin, (5) init Firebase en main.dart, (6) testear en dispositivo real | **ALTA** | P2.1 | Descubierto en audit de FCM config |

---

## Dudas del spec (a resolver)

Detectadas durante audit del 2026-05-06. Ítems que **están en el código pero NO en el spec**, o que tienen ambigüedad:

| # | Item | Status | Nota |
|---|---|---|---|
| Q1 | Tabla `benefit_claims` — existe en `003_events_tables.sql` y se usa activamente, pero no está en spec §4 | ⏳ Pendiente decidir | ¿Es parte del modelo oficial o agregado ad-hoc? ¿Mantener o refactorizar? |
| Q2 | ~~Columna `required_tier_id` en events — no incluida en spec §4~~ | ✅ Resuelto | Eliminada del schema en migration 008. Eventos no tienen gating por tier en MVP. Si en futuro se necesita, se agrega como nueva migration. |
| Q3 | Módulo `scanner` — no en spec §5, escaneo de QR de customer paralelo al coupon validate flow §6.5 | ⏳ Pendiente decidir | ¿Coexisten o el scanner reemplaza al coupon validate? |
| Q4 | `coupon_issued` job type creado por handler pero no procesado por worker — falla silenciosamente | ⚠️ Bug confirmado | Al emitir cupón de cumple/manual, probable que NO se mande push. Verificar y arreglar |

---

## Files Touched This Session

- `backend/migrations/011_tables_zone.sql` — [NEW] zone column + name unique index
- `backend/queries/coupons.sql` — added ListAllCoupons, GetCouponByID
- `backend/queries/tables.sql` — zone support + UpsertTableByName
- `backend/internal/db/*` — sqlc regenerated
- `backend/internal/coupons/handler.go` — added GET list, GET detail, POST redeem by ID
- `backend/internal/checkins/handler.go` — zone support in create/update
- `backend/internal/checkins/pdf_stickers.go` — [NEW] PDF sticker generator
- `backend/cmd/seed/main.go` — added 33 table seeds
- `backend/go.mod` / `backend/go.sum` — +gofpdf, +go-qrcode
- `web/app/api/coupons/route.ts` — extended proxy (GET/POST)
- `web/app/api/tables/route.ts` — [NEW] full CRUD proxy + PDF passthrough
- `web/app/(admin)/admin/coupons/page.tsx` — replaced placeholder with list page
- `web/app/(admin)/admin/coupons/[id]/page.tsx` — [NEW] coupon detail page
- `web/app/(admin)/admin/tables/page.tsx` — replaced placeholder with CRUD page
- `.agent/state.md` — B2 decisions log entry

---

## Notes / Scratch

- **Stack del owner:** Mariano corre Fieston (en marketing/payment-config), FacePay (stand-by), NextGen Crypto (stand-by). **Snailey Walker tiene foco completo.** No hay apuro de tiempo — trabajamos metódicamente, calidad sobre velocidad.
- **Apple Developer + Google Play:** Mariano va a usar cuentas de su empresa. Pendiente verificar:
  - Conflicto de propiedad intelectual (la app pertenece a la entidad publicadora)
  - Branding visible al usuario ("Por ACME SA" vs "Por Snailey Walker")
  - Workflow de signing y deploy (Mariano necesita poder firmar releases)
- **Meta Business Account:** Mariano tiene que iniciarlo. Es lo que más tarda en aprobar (días/semanas). Prioritario aunque no urgente.
- **Templates en `.agent/templates/`:** restaurados por Mariano. Para próximas features tipo CRUD admin, leer templates primero (`admin_list_page.tsx`, `admin_list_table.tsx`, `admin_detail_page.tsx`, `feature_handler.go`, `feature_service.go`, `feature_screen.dart`).
- **Backups en `_backups/`:** gitignored. Mariano hace backup defensivo antes de operaciones de cleanup.

---

## Convenciones del Workflow

1. **Un objetivo claro por turno.** No mezclar "P1.2 + B1c + audit" en un solo turno.
2. **Diagnóstico antes de acción** para tareas de complejidad media-alta. Esperar aprobación del usuario antes de codear.
3. **Verificación end-to-end** (no solo "tests pasan"): ejecutar el caso real, capturar screenshots/outputs.
4. **Commit incremental por feature** con Conventional Commits (`feat`, `fix`, `chore`, `docs`, `refactor`).
5. **Update de state.md** al final de cada turno con Decisions Log + TECH_DEBT changes.
6. **OBSERVACIONES** en el reporte final para cualquier hallazgo no atacado en este turno.

---

**End of state.md**
