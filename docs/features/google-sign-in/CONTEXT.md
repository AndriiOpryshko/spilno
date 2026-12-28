---
status: Living
retrospective: true
sources: ["PR #87", "PR #92", "PR #100"]
updated_at: "2026-12-28"
---

# Domain Context — google-sign-in

> Written after the feature shipped, from PR #87, #92 and #100, their code and the parent contexts.

Defined elsewhere and used here unchanged: адміністратор, ревізійна комісія (ревізор), член правління in
[board-protocol](../board-protocol/CONTEXT.md); оператор, голова правління, заявка на підключення, вимкнене ОСББ in
[association-onboarding](../association-onboarding/CONTEXT.md).

## Glossary

- спосіб входу — the one way an installation signs people in: Google, the temporary password, or the development sign-in. Exactly one may be on. NOT a choice the person makes on the sign-in page.
- допущений — a person the installation lets in: the адміністратор and whoever is on the current roster; on a hosted installation the оператор alone. NOT everyone with a verified Google account.
- тимчасовий пароль — the one password of the адміністратор (оператор) from the server's settings ([repo ADR 0005](../../adr/0005-temporary-operator-password-sign-in.md)). NOT a password of a member; spilno keeps none.
- сесія — what a person has after a sign-in, for 30 days or until they sign out. NOT the right to read an association: that is asked of the roster on every request.
- згода на сховище — the separate permission a person gives Google so that spilno keeps files on their Drive. NOT the sign-in, even with the same account.

## Invariants

- Exactly one спосіб входу can be on; the program must never start with two.
- A person who is not допущений never gets an account or a сесія stored.
- An address Google has not verified never opens a сесія.
- A new тимчасовий пароль always ends the sessions opened with the old one; a new адміністратор's address always ends every session opened through Google.
- The person who signed in with the тимчасовий пароль always stays the same account after the first sign-in through Google.
- The development sign-in must never serve a site that is not on the same machine.
- Of the people on the roster only the адміністратор, signing in through Google, can hold the association's files on their own account.
- spilno never asks Google for more than the files it created itself.

## Sentinel errors

- `identity.session_required`
- `identity.not_current_member`
- `identity.storage_account_personal`

A person who is not допущений gets no code: they land on «Немає доступу».

## Org-filter invariant

- `accounts` and `sessions` belong to a person, not to an association: they have no `association_id` (dropped by
  `services/core/migrations/00037_drop_accounts_association_id.sql`) and no filter.
- Everything a session then reads is filtered by the `association_id` of the path; a person off its roster gets
  `identity.not_current_member`, the same for an existing and a missing id
  ([association-onboarding ADR-0002](../association-onboarding/adr/0002-put-the-association-id-in-every-association-scoped-path.md),
  [ADR-0003](../association-onboarding/adr/0003-enforce-association-isolation-with-postgres-row-level-security.md)).

## Out of scope

- Opening the association and the hosted variant: [self-hosted-setup](../self-hosted-setup/PRD.md).
- What a ревізор and an адміністратор off the board may change: repo ADR 0007 and 0008.
