---
id: AR3
title: "Keep the association's requisites and decide who may save"
layer: ports
ao_layer: http
context: identity
deps: [AR1]
acs: [AC-01, AC-02, AC-03, AC-11, AC-12, AC-13]
adrs: ["0009", "0008"]
errors: [identity.application_invalid, identity.session_required, identity.not_current_member, identity.board_only, identity.association_disabled, identity.self_hosted_only]
files_hint: ["services/core/internal/identity/domain/requisites.go", "services/core/internal/identity/adapters/postgres/requisites.go", "services/core/internal/identity/adapters/http/requisites.go", "services/core/internal/identity/guard.go", "services/core/internal/identity/domain/access.go", "services/core/api/openapi.yaml"]
est: M
owner: "Andrii Opryshko"
status: done
commits: ["f539f36", "1102e4e"]
---

# AR3 - Keep the association's requisites and decide who may save

## Why

identity owns the association, so also how it is reached and paid. Satisfies AC-01, AC-02, AC-03, AC-11, AC-12, AC-13 of [PRD §5](../PRD.md#5-acceptance-criteria).

## What

- `getAssociationRequisites`, `updateAssociationRequisites`; the save replaces all four values.
- Phone and IBAN are normalised; the IBAN check number is verified.
- The guard answers 404 for the four operations of the feature where many associations are served, and lets the admin off the board save.

Commits: `f539f36`, `1102e4e`.

## Definition of Done

- [x] Save, clear, refusals and the ревізор: `TestAssociationRequisites`, `TestRequisitesNormalize`.
- [x] Another association sees nothing: `TestRequisitesAreScopedToTheirAssociation`.
- [x] Many associations: `TestHostedInstallationHasNoOpeningAndNoEditing`.
