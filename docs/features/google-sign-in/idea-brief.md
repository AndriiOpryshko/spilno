---
status: Draft
skill: ao-discovery
retrospective: true
sources: ["PR #87", "PR #92", "PR #93", "PR #100"]
owner: "Andrii Opryshko"
reviewers: []
updated_at: "2026-12-28"
feature_size: "M"
stage: "01"
value_score:
  rice: N/A
  state: proposed
feasibility_state: proposed
---

# Idea Brief — google-sign-in

> Written after the feature shipped, from PR #87, #92, #93 and #100, their code, repo ADR
> [0005](../../adr/0005-temporary-operator-password-sign-in.md), [0006](../../adr/0006-one-google-account-signs-in-and-holds-the-files.md),
> [0007](../../adr/0007-one-association-per-installation-by-default.md) and the
> [association-onboarding](../association-onboarding/PRD.md) and [board-protocol](../board-protocol/PRD.md) documents.

## 1. Raw idea

No interview was recorded. The owner's setup guide for PR #92 states the wanted result:

> Входиш лише ти, документи лягають у теку `spilno` на твоєму Drive.

## 2. Problem

The deployed server had no usable sign-in: the chosen provider was not built, so the entry page failed with an error
that looked like a network one, and the development sign-in lets anyone in as anyone, so it must never run on a server
(PR #87).

## 3. Users

- The person who runs the installation: the оператор, since PR #100 the адміністратор.
- Since PR #100, the board and the ревізор on the current roster.
- A stranger with a Google account, who must get nothing.

## 4. Why now

The first release needed one person to sign in, keep files and work on a real server (PR #92, ADR 0006).

## 5. Out of scope

- Opening the association, its settings and the hosted / self-hosted split: [self-hosted-setup](../self-hosted-setup/PRD.md).
- Deleting a справа or a draft, Drive folders per справа, hints: shipped in the same PR #92, not part of this feature.
- Co-owners as viewers: not in the first version (ADR 0007).

## 6. Status quo and alternatives

### Status quo
Before PR #87 only the development sign-in existed. PR #87 added one login with one password as a stopgap.

### Alternatives
N/A - no product research recorded at the time.

## 7. Strategic approaches

N/A - three approaches were not recorded. What was really chosen between is in the ADRs: sign-in through a provider, a
link by mail or own passwords ([board-protocol ADR-0003](../board-protocol/adr/0003-sign-in-with-oidc-and-postgres-sessions.md)).

## 8. Multi-perspective feedback

N/A - not recorded at the time.

## 9. Trade-offs and edge cases

- One person is both the оператор and the голова: nobody can approve their own заявка, so the association is opened
  another way and the refusal stays (ADR 0006).
- The account opened with the password must stay the same person after the move to Google (ADR 0005, 0006).
- A password leaks, or the адміністратор changes: sessions opened before must end.
- A verified Google account that is not on the roster; an address Google has not verified.
- The person cancels on Google's page: they see a technical text, not a page (known in PR #92).
- The адміністратор's own Google account holds the association's files.

## 10. Risks

- Anyone with a Google account can reach the sign-in, so the refusal must come before anything is stored (ADR 0006).
- Whoever controls the server's settings file controls the адміністратор's address (ADR 0007).
- Password attempts are not counted (ADR 0005).

## 11. RICE — Claude proposed

N/A - not recorded at the time; no inputs exist to compute it from.

## 12. Feasibility — Claude proposed

N/A - not recorded at the time; the feature is on main.

## 13. Recommendation

What was done: a password first, so that the server became usable, then Google for one address, then Google for the
адміністратор and the roster. Reasons and rejected options are in ADR 0005, 0006 and 0007.

## 14. Parked & rejected approaches

| # | Approach | Status | Reason | Revisit trigger |
|---|---|:---:|---|---|
| 1 | Own passwords or a mail link for everyone | rejected | board-protocol ADR-0003: nothing to store or send | none recorded |
| 2 | Several адміністратори set on screen | rejected | ADR 0007: one address needs no panel | none recorded |
| 3 | Access to every Google document of the account | dropped | ADR 0006: spilno needs its own files only | none recorded |

## 15. Open questions

See [PRD §8](./PRD.md#8-open-questions).

## 16. Source of truth

| Value | Source | Written by | Who may change it |
|---|---|---|---|
| Address of the адміністратор | the installation's settings file | whoever installs | the same person |
| Addresses of the board and the ревізор | the roster | the board, the адміністратор | the same |
| Who the person is | Google's signed answer | Google | nobody in spilno |

No AI takes part in sign-in.

## 17. Repo reference

- **Bounded context**: `identity`.
- **Adjacent modules**: `services/core/internal/identity`, `services/core/internal/platform/google`, `services/core/cmd/api`,
  `apps/web/src/features/identity/shell`.
- **Error codes used**: `identity.session_required`, `identity.not_current_member`, `identity.storage_account_personal`.

## 18. Legal and competence check

- **Who decides**: the roster says who is on the board; access follows the term.
- **Personal data**: the address and the Google account identifier, described in [privacy.md](../../privacy.md).
- **Charter limits, meeting decisions**: N/A - not recorded at the time.
- **What happens if this is wrong**: a stranger reads co-owners' data, or the board loses access to its records.

## Related

[CONTEXT](./CONTEXT.md) · [PRD](./PRD.md) · [SAD](./sad.md) · [association-onboarding brief](../association-onboarding/idea-brief.md)
