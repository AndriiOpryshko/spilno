---
status: Living
updated_at: "2026-12-28"
retrospective: true
sources: ["PR #100", "PR #101", "PR #103"]
---

# Domain Context — self-hosted-setup

> Written after the feature shipped, from PR #100, #101 and #103, their code and the CONTEXT files of association-onboarding and board-protocol.

Defined elsewhere and used here unchanged: відкрити ОСББ, вимкнене ОСББ, заявка на підключення, оператор, підключене ОСББ in
[association-onboarding](../association-onboarding/CONTEXT.md); адміністратор, головуючий, член правління, ревізійна комісія (its member is the ревізор) in
[board-protocol](../board-protocol/CONTEXT.md).

## Glossary

- установка — one running copy of spilno with its own database and settings file; by default it serves one ОСББ. NOT an ОСББ (an installation may have none yet).
- режим багатьох ОСББ — the variant switched on by `SPILNO_HOSTED=true`, with заявки, the оператор's section and the picker. NOT the default; it is kept working but not developed ([repo ADR 0007](../../adr/0007-one-association-per-installation-by-default.md)).
- перший запуск — the state of an installation without an ОСББ, in which the адміністратор sees «Відкрийте своє ОСББ». NOT the first start of the server.
- адміністратор поза правлінням — the адміністратор without a current entry as голова or член правління. NOT a ревізор (who manages nothing), though one person may be both.

## Invariants

- An installation that is not in the режим багатьох ОСББ never serves more than one ОСББ.
- An ОСББ is opened once, however many openings arrive at the same moment.
- Opening in the browser never puts anybody on the roster.
- The адміністратор's access never depends on the roster.
- A ревізор never changes anything, and is never on a protocol's board, its головуючий or the person of a decision.
- A roster entry never moves between the board and the ревізор.
- A person who is neither the адміністратор nor on the current roster never gets an account or a session.
- Another storage account never replaces the connected one while the ОСББ has a file.

## Sentinel errors

- `identity.association_already_connected`
- `identity.application_invalid`
- `identity.not_operator`
- `identity.self_hosted_only`
- `identity.hosted_only`
- `identity.board_only`
- `identity.not_current_member`
- `identity.association_disabled`
- `identity.session_required`
- `identity.storage_has_files`
- `identity.storage_account_personal`
- `governance.roster_entry_invalid`

## Org-filter invariant

Column `association_id`; scoped reads and writes run in `db.InAssociation` under the RLS policies
([association-onboarding ADR-0003](../association-onboarding/adr/0003-enforce-association-isolation-with-postgres-row-level-security.md)). A person off the roster gets the same
`identity.not_current_member` for an existing and a missing ОСББ. The table `associations` itself has no policy: the id checked by the guard is the only
protection of its update.

## Out of scope

Requisites and the fund ([association-requisites](../association-requisites/PRD.md)), the Google provider ([google-sign-in](../google-sign-in/PRD.md)), the history of changes ([repo ADR 0010](../../adr/0010-keep-the-history-of-changes-in-governance.md)).
