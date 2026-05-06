# `.agent/templates/` — Boilerplate for fast cloning

These templates exist to make repetitive work cheap. **The first instance of each pattern is hand-written carefully here. Every subsequent instance is copy + rename + targeted edits.** This saves significant tokens and keeps patterns consistent across the codebase.

---

## How to use a template

1. **Copy** the template to its real destination (paths in each file's header comment).
2. **Find-and-replace** the placeholder tokens — order matters, do longest first to avoid partial matches:
   - `<Feature>` → PascalCase entity name (e.g. `Customer`, `Event`, `Tier`)
   - `<feature>` → lowercase singular (e.g. `customer`, `event`, `tier`)
   - `<features>` → lowercase plural for URL paths (e.g. `customers`, `events`, `tiers`)
3. **Adjust the entity-specific bits** — fields in structs, columns in tables, validation rules, form fields. The skeleton stays; the data shape is yours.
4. **Run codegen** if the template has companion generated files:
   - Backend: `make generate` (sqlc + mockgen)
   - Mobile: `cd mobile && dart run build_runner build --delete-conflicting-outputs`

---

## Template index

| Template | Destination pattern | Companion files |
|---|---|---|
| `feature_handler.go` | `backend/internal/<feature>/handler.go` | requires `types.go` (define request/response structs) |
| `feature_service.go` | `backend/internal/<feature>/service.go` | requires sqlc queries in `backend/queries/<feature>.sql` |
| `admin_list_page.tsx` | `web/app/(admin)/admin/<feature>/page.tsx` | pairs with `admin_list_table.tsx` |
| `admin_list_table.tsx` | `web/app/(admin)/admin/<feature>/_components/<feature>-table.tsx` | uses `web/lib/api/<feature>.ts` |
| `admin_detail_page.tsx` | `web/app/(admin)/admin/<feature>/[id]/page.tsx` and `.../new/page.tsx` | uses same zod schema for create+update |
| `feature_screen.dart` | `mobile/lib/features/<feature>/presentation/<feature>_screen.dart` | inline-commented companion files for providers, API client, and tests |

---

## Project-specific conventions to apply

When copying these templates into Snailey Walker Rewards specifically:

- Use `getServerSession(authOptions)` from `web/lib/auth.ts` (NOT bare `getServerSession()`)
- Use the URL fallback chain: `process.env.INTERNAL_API_URL || process.env.NEXT_PUBLIC_API_URL || 'http://localhost:8080'`
- Apply the `unwrap()` helper for Go null wrappers (`sql.NullString` returned as `{String, Valid}`) until the backend is fixed
- All user-facing strings in Argentine Spanish (es-AR), hardcoded is OK until i18n debt is paid
- shadcn/ui components for primitives (Table, Button, Dialog, Form, etc.)
- TanStack Query for client-side data fetching and mutations

---

## Rules for keeping templates useful

1. **If a template starts to drift from real code, fix the template first, then propagate.** Don't let templates rot.
2. **Only put truly common boilerplate here.** If a feature needs something unique (e.g. coupon validation has a camera scanner), don't twist the template to fit — write that screen by hand.
3. **Templates compile in isolation? No, but they should be syntactically close.** Placeholder symbols are intentional (`<Feature>`, `<feature>`) so a syntax check catches if you forgot to replace them.
4. **One template per concept.** Don't merge "list page" and "detail page" into one mega-template. Composition over configuration.

---

## When to NOT use a template

Skip the template and write fresh when:

- The feature has a unique interaction model (e.g. the QR scanner screen, the coupon redemption flow, the events publish hook).
- The data model is non-CRUD (e.g. notification jobs are queue-driven, not REST CRUD).
- You're writing a one-off (e.g. the public landing page).

Templates are for the long tail of CRUD-shaped features (events, customers, tiers, tables, coupons, transactions). Anything special, build bespoke.

---

## Updating this folder

If you find yourself copy-pasting a pattern more than twice, **promote it to a template here**. Document it in this README. That's the rule.
