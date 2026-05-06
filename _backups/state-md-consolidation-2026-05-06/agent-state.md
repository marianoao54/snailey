# Snailey Walker Rewards - Agent State & Decisions

## Decisiones Técnicas Iniciales (Core)
- **Stack Tecnológico**: Flutter para la app móvil (cross-platform), Golang para el backend de alto rendimiento.
- **Transactions**: Se implementó un esquema de "manual transactions", donde el barman valida operaciones visualmente.
- **Regla de Puntos**: La conversión estricta es 1 ARS = 1 punto.
- **Autenticación**: OTP (One Time Password) preferentemente vía WhatsApp, con fallback a Email.
- **Identidad Digital**: El código QR de usuario en la app sirve como token de identidad que se auto-refresca cada 30 segundos (previene capturas de pantalla).
- **Manejo de FCM Tokens**: Se guardan en una tabla dedicada (`fcm_tokens` o columna, según la evolución del proyecto) para envío de push notifications a través de Firebase.

## Estado de los 5 BLOCKERs Originales
1. **[RESUELTO PARCIALMENTE] Apple Team ID (AASA)**: El archivo `apple-app-site-association` fue generado y servido desde la web pública, pero aún contiene el placeholder `TEAMID.com.snaileywalker.mobile` (Pendiente reemplazar por el real antes de subir a App Store).
2. **[RESUELTO PARCIALMENTE] Android SHA-256 (App Links)**: El archivo `assetlinks.json` fue generado y servido en `.well-known`, pero contiene el placeholder `FA:C6:17:45:...` (Pendiente reemplazar por la huella del certificado de firma real).
3. **[RESUELTO] Firebase Admin SDK Credentials**: Se expuso la variable de entorno `FCM_CREDENTIALS_JSON_PATH` en el Docker Compose de producción para montar el archivo JSON con los secretos de GCP de forma segura.
4. **[RESUELTO] Cleartext Traffic en iOS/Android Debug**: Se ajustó `network_security_config_debug.xml` y la directiva `NSAllowsLocalNetworking` en `Info.plist` para que la app pueda consumir la API local en HTTP durante desarrollo, forzando HTTPS en release.
5. **[RESUELTO] CI/CD de Producción**: Se implementaron Docker Compose y un flujo de GitHub Actions funcional para el despliegue automático en el VPS, más un proxy reverso Caddy para gestión de certificados TLS automáticos.

## TECH_DEBT Declarados (Post-MVP)
- **Coverage Backend < 70%**: Llegar al 70% usando mocks puros (`go-sqlmock`) en un proyecto estructurado con SQLC es un camino demasiado acoplado e inestable. **El camino correcto, según la especificación original, es usar `testcontainers-go`** para levantar una instancia real de PostgreSQL efímera durante los tests de integración de los handlers y repositorios. Esto queda agendado como deuda técnica prioritaria.
- **Flutter L10n**: Se extrajeron los strings base a `lib/l10n/app_es.arb` y se configuró la generación automática, pero todavía existen widgets dentro del código con textos estáticos (hardcodeados) que deben reemplazarse por llamadas a `AppLocalizations.of(context)`.
- **Revisar trimestralmente vulnerabilidades en Firebase Admin SDK Go v4.15.0** y sus dependencias GCP pinneadas. Upgrade del SDK requiere primero subir Go a >= 1.23 (y actualizar Dockerfile).
- **Worker falla al conectar a DB**: El worker intenta conectar a `localhost:5432` en vez de al host `postgres` del servicio Docker. Requiere revisión del parseo de `DB_URL` en `cmd/worker/main.go`.
- **NextAuth NO_SECRET en producción**: El web container emite `NO_SECRET` errors. Requiere agregar `NEXTAUTH_SECRET` como env var en `docker-compose.yml`.
- **Migraciones no se auto-ejecutan**: El stack arranca sin correr `goose up`. Se necesita un init-container o script de entrypoint que ejecute migraciones antes de levantar la API.

---

## Decisions Log

- [2026-05-05] Firebase Admin SDK Go fijado a v4.15.0. Razón: la versión v4.16.0+ del SDK subió su minimum Go a 1.22+ pero sus dependencias transitivas (particularmente `cloud.google.com/go/auth`) exigen Go >= 1.25. La v4.15.0 declara `go 1.21` en su go.mod y usa `cloud.google.com/go v0.112.1` sin depender de `cloud.google.com/go/auth`, manteniéndola compatible con Go 1.22. La v4.14.1 también era candidata (declara `go 1.20`, mismas deps GCP), pero v4.15.0 fue elegida por incluir bugfixes de Storage emulator y `TotpInfo` en Auth sin cambiar el árbol de dependencias.
- [2026-05-05] Dependencias Go directas downgradedadas para mantener Go 1.22: `go-playground/validator v10.30.2 → v10.22.0` (la v10.30.2 trae `x/crypto v0.49.0` que requiere Go 1.25; v10.22.0 usa `x/crypto v0.19.0`), `rs/zerolog v1.35.1 → v1.33.0`, `golang-jwt/jwt/v5 v5.3.1 → v5.2.1`, `lib/pq v1.12.3 → v1.10.9`. Todas siguen siendo semver-compatibles y no afectan la API pública.
- [2026-05-05] Next.js web build en Docker: el error "Cannot find module next/dist/bin/next" fue causado por pnpm v10.33.3 bloqueando postinstall scripts de `@swc/core` por defecto. Fix: se creó `web/.npmrc` con `onlyBuiltDependencies=@swc/core,sharp,@parcel/watcher` para permitir los build scripts necesarios. Se creó `web/.dockerignore` para excluir `node_modules` y `.next` del build context (redujo context transfer de ~400MB a ~2MB).

---

## Historical Context (M1 to M6)

### Fase 1: Arquitectura Base y Notificaciones (M1)
- **Golang Backend**: Se estructuró usando Patrón de Repositorio (vía SQLC) e Inyección de Dependencias.
- **Firebase Cloud Messaging (FCM)**: Implementado para notificaciones push en tiempo real a través de la tabla `notification_jobs` y procesadas asíncronamente por el Worker.

### Fase 2: Escaneo de QR y Check-ins (M2)
- **Check-ins**: Se implementó la validación de idempotencia (`CheckCheckinExistsToday`) para prevenir dobles check-ins en la misma mesa el mismo día.

### Fase 3: Cumpleaños y Cupones (M5)
- **Cron de Cumpleaños**: Ejecuta a las 09:00 ART (`America/Argentina/Buenos_Aires`).
- **Brightness Boost**: Integración de `screen_brightness` en Flutter.
- **Web Admin Scanner**: Staff usa escáner QR mediante la interfaz `/v1/admin/validate`.

