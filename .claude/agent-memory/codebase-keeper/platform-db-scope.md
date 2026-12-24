---
name: platform-db-scope
description: How platform/db InAssociation, From and InScope confine a transaction to one ОСББ (association) via set_config and RLS
metadata:
  type: project
---

- `InAssociation` sets `app.association_id` and `app.actor_email` with `set_config(..., true)`, so the value is transaction-local; RLS policies read it with `current_setting('app.association_id', true)` and see no rows when it is unset, except `board_member_revisions`, which also shows a person their own rows by `app.actor_email` (services/core/internal/platform/db/db.go:24, db.go:61; services/core/migrations/00045_enable_rls_governance.sql:14-15, :29-31, 2026-12-24).
- A nested `InAssociation` reuses the open transaction only for the same association; for another association it returns `ErrOtherAssociation` (services/core/internal/platform/db/db.go:43-47, 2026-12-24).
- `From` returns the scoped transaction only from a ctx built by `InAssociation`; otherwise it bumps the `platform.db.association_unset` counter and returns `ErrNoTransaction` (services/core/internal/platform/db/db.go:76-85, 2026-12-24).
- `InScope` reuses the transaction already in ctx; otherwise it opens one for the association and actor stored by `WithScope`, and returns `ErrNoTransaction` when neither is present (services/core/internal/platform/db/db.go:106-114, 2026-12-24).
- Trap: `WithScope` holds no connection, so `InScope` opens its own transaction only when called after the enclosing one has committed (services/core/internal/platform/db/db.go:96-98, 2026-12-24).

**Why:** `InAssociation` is the only place in this package that sends the association id to Postgres (`InScope` opens its transaction through it, `From` only returns the open one), so the RLS policies depend on it.
**How to apply:** when checking that a query is confined to one ОСББ, check that it runs on the runner from `From`, inside `InAssociation` or inside `InScope` (which also works on its own after `WithScope`), and confirm the table has an RLS policy (see migrations/00045 as the pattern).
