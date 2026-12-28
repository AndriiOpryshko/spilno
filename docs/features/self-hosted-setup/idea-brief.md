---
status: Draft
skill: ao-discovery
owner: "Andrii Opryshko"
reviewers: []
updated_at: "2026-12-28"
retrospective: true
sources: ["PR #100", "PR #101", "PR #103", "task-lead log self-hosted", "task-lead log installation-setup"]
feature_size: M
stage: "01"
depth: easy
ticket: ""
value_score:
  rice: "N/A"
  state: proposed
feasibility_state: proposed
---

# Idea Brief — self-hosted-setup

> Written after the feature shipped, from PR #100, #101 and #103, their code, the task-lead logs, [repo ADR 0007](../../adr/0007-one-association-per-installation-by-default.md), [repo ADR 0008](../../adr/0008-the-admin-configures-the-installation-in-the-browser.md) and [association-onboarding](../association-onboarding/PRD.md). No discovery interview was held; the owner answered questions before each part.

## 1. Raw idea
The part about the setup in the browser (PR #103), the owner's words of 2026-12-27:

> хочу щоб для деплоя свого можна було налаштовувати ОСББ, сетати його параметри, налаштовувати сховище, тощо

> да, це більше про юзер сетінгі, не про серверні

The words behind PR #100 are not in the sources; its reason is recorded in repo ADR 0007.

## 2. Problem
Not every ОСББ will trust a third-party system to read its documents (repo ADR 0007). Until this feature one server served
many associations, each let in through a заявка that the оператор reviewed. After the first step, one's own installation
still had to be opened by a command on the server, its name, code and address could not be corrected, and the first real
адміністратор got stuck: every write control was gone and nothing said why (PR #101, #103).

## 3. Users
- адміністратор: installs spilno, opens the ОСББ, adds people, connects the storage; may not be on the board.
- член правління, including the голова: signs in, writes protocols, corrects the settings.
- ревізор: reads what the board reads.
- Frequency: the opening happens once per installation; the rest N/A - not recorded at the time.

## 4. Why now
The owner wanted an association to be able to run spilno itself, and the server in use held one association, which became
the first installation of this kind with its data kept (repo ADR 0007; task-lead log, self-hosted/status.md).

## 5. Out of scope
- Access for співвласники.
- Files on the local disk instead of Google Drive (postponed).
- Several admins, or an admin panel.
- Passwords, keys and the admin's address on screen: they stay in the server's settings file.
- Moving the files to another Drive account ([T138](../association-onboarding/tasks/T138-move-the-storage-to-another-account.md), not done).
- Contacts, accounts and the fund: [association-requisites](../association-requisites/PRD.md). Google sign-in itself: [google-sign-in](../google-sign-in/PRD.md).

## 6. Status quo and alternatives

### Status quo
Before PR #100: заявка → decision of the оператор → work. Before PR #103: a command on the server for the opening, and no way
to correct the data.

### Alternatives
N/A - no research of other products was recorded.

## 7. Strategic approaches
Only what the ADRs record as considered:
- **A. One code base, one ОСББ per installation by default (chosen).** Trade-off: two variants share the code, and the one
  for many associations is kept working but not developed.
- **B. A separate code base for one's own installation.** Rejected: two copies would drift.

The owner's answers before the work, 2026-12-27 (task-lead logs, self-hosted/status.md and installation-setup/answers.md):
the ревізор sees everything the board sees and manages nobody; the адміністратор and the board both manage people, посади and
the storage; the адміністратор's access cannot be removed through the roster; files stay on the ОСББ's Google Drive and the texts say
so; more than one ОСББ in the database gets a clear refusal; the адміністратор off the board may save the protocol settings.

## 8. Multi-perspective feedback
Before the work: N/A - not recorded. The owner tried both parts on a stand; one remark changed the scope:
> а чого одразу пускає, тож секьюріті дира

The development sign-in could be switched on for a public address; it is now refused there (commit `8778e66`).

## 9. Trade-offs and edge cases
- Two openings at the same moment; a database that already holds several associations.
- The адміністратор is not on the board, or the board ends their entry.
- A person moves between the board and the ревізор: that would rewrite who sat on the board at past meetings.
- Another Drive account while files exist.

## 10. Risks
- Whoever controls the machine and its settings file controls the admin address and the database (repo ADR 0007).
- Each installation makes its own copies of the database; automatic ones do not exist (repo ADR 0007).
- Going back to a version older than PR #100 would give a ревізор the rights of the board: end their terms first (task-lead log, self-hosted/user-review.md).

## 11. RICE
N/A - not recorded at the time. **State**: proposed.

## 12. Feasibility
N/A - not assessed at the time; the feature shipped in three PRs. **State**: proposed.

## 13. Recommendation
**Selected: Approach A** (repo ADR 0007), completed by the setup in the browser (repo ADR 0008). The owner approved splitting the
setup into three PRs: the first run, data, settings and storage (PR #103, here); contacts, accounts and the fund; the Drive move.

## 14. Parked & rejected approaches
| # | Approach | Status | Reason | Revisit trigger |
|---|---|:---:|---|---|
| 1 | A separate code base | rejected | two copies would drift | N/A |
| 2 | Several admins set on screen | rejected | one address set at installation needs no panel | N/A |
| 3 | Only the адміністратор manages people | rejected | the owner chose that the board does too | N/A |
| 4 | A ревізор limited to signed protocols | rejected | the ревізор checks the board's work and reads what it reads | N/A |
| 5 | Files on the local disk | parked | a possible later task | not recorded |
| 6 | Opening only by the server command | rejected | needs the server for every fresh installation and cannot correct a typo | N/A |
| 7 | The admin joins the board first | rejected | would claim an office they do not hold | N/A |

## 15. Open questions
Kept in [PRD §8](./PRD.md#8-open-questions).

## 16. Source of truth
| Value | Source | Written by | Who may change it |
|---|---|---|---|
| назва, ЄДРПОУ, address | typed at the opening | person | правління, адміністратор |
| who is the адміністратор | the server's settings file | person at installation | whoever controls that file |
| посада and term | the roster | person | правління, адміністратор |
| account of the storage | the Google consent | data | правління, адміністратор, until the first file |

AI writes nothing here.

## 17. Repo reference
- **Bounded contexts**: `identity` (access, opening, storage), `governance` (roster, protocol settings).
- **Adjacent modules**: `services/core/cmd/api`, `apps/web/src/features/identity`.
- **Sentinel errors**: [CONTEXT](./CONTEXT.md#sentinel-errors).

## 18. Legal and competence check
- **Who decides**: the board writes protocols; neither the адміністратор off the board nor the ревізор does (repo ADR 0007).
- **Charter limits**: N/A - not recorded at the time.

## Related
- [CONTEXT](./CONTEXT.md) · [PRD](./PRD.md) · [association-onboarding brief](../association-onboarding/idea-brief.md)
