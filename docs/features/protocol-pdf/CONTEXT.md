---
status: Living
retrospective: true
sources: ["PR #109", "board-protocol CONTEXT", "board-protocol ADR-0024"]
updated_at: "2026-12-28"
---

# Domain Context — protocol-pdf

> Written after the feature shipped, from PR #109, its code and the parent [CONTEXT](../board-protocol/CONTEXT.md).

Defined in the parent [CONTEXT](../board-protocol/CONTEXT.md) with the same meaning here: чернетка, готовий до голосування,
готовий до підпису, підписаний, знятий з розгляду, друкована копія, попереднє голосування, раунд опитування, перед PDF,
головуючий, член правління, ревізійна комісія (ревізор), адміністратор, картка документа. On screen чернетка reads
«Формування» and готовий до голосування reads «Голосування».

## Glossary

- завершення голосування — a член правління ends the round: the protocol takes its number and becomes готовий до підпису. NOT a decision that an item is adopted.
- зафіксований зміст — everything the проєкт протоколу prints, kept with the round as it was when the vote opened. NOT the texts of the чернетка, which may change after a return.
- недійсний PDF — a друкована копія replaced by a later one or left behind by a return to формування; it stays in the storage and holds no number. NOT a deleted file.
- номер протоколу — the number a protocol holds from завершення голосування until a return to формування; one running sequence of the association, without the year. NOT the number printed on a недійсний PDF.
- PDF для підпису — the друкована копія with the number and the date, made when the vote is finished and again after every change of either. NOT the signed scan.
- перенумерація за датами — new numbers for the protocols готовий до підпису in the order of their meeting dates, accepted as one list. NOT a change of one number.
- перший номер — the number of the protocol settings the sequence starts from. NOT the next number, which also looks at the numbers held.
- проєкт протоколу — the друкована копія the board votes on: no number, and on every page a mark that it is not for signing. NOT the PDF для підпису.

## Invariants

- A protocol in чернетка or готовий до голосування never holds a number.
- Two protocols of one association never hold the same number.
- A protocol готовий до голосування or готовий до підпису always has exactly one PDF that is not недійсний; in готовий до підпису it carries the number the protocol holds.
- зафіксований зміст can never change after the vote opened; only the number and the meeting date are laid over it.
- A член правління can never vote for somebody else.
- The перший номер can never change while any protocol holds a number.
- An action that makes a PDF is always recorded whole or not at all.

## Sentinel errors

- `governance.draft_incomplete` — «Перед PDF» still has a blocking line.
- `governance.settings_missing` — the protocol settings are not saved.
- `governance.draft_revision_conflict` — the protocol or something printed changed since it was read.
- `governance.transition_not_allowed` — the state does not allow the action.
- `governance.protocol_locked` — the protocol is signed.
- `governance.poll_not_open` — the round is closed or the protocol is not in voting.
- `governance.vote_on_behalf` — a vote for another member.
- `governance.protocol_number_taken` — another protocol holds the number.
- `governance.renumbering_changed` — the accepted list is no longer the computed one.
- `governance.register_start_locked` — the перший номер changed while a number is held.
- `governance.protocol_not_deletable` — not a чернетка, or one that once had a PDF or a round.
- `governance.drive_not_connected` — the association has no storage.
- `governance.storage_unavailable` — the storage did not take the file.
- `identity.board_only` — the адміністратор who is not on the board tried to change something.
- `identity.not_current_member` — the person is not on the current roster.

## Org-filter invariant

- Every query filters by `association_id` ([ADR-0015](../board-protocol/adr/0015-scope-owned-rows-to-one-association-with-explicit-query-filters.md)) and runs inside the association's scope, where the row policies filter again.
- A protocol of another association answers "not found", as a missing one does; the renumbering list never names it. The numbers of two associations are independent.

## Out of scope

- The signed scan, locking and withdrawal: [T29](../board-protocol/tasks/T29-lock-with-signed-copy.md), [T30](../board-protocol/tasks/T30-withdraw-and-copy.md).
- Editing the чернетка: [protocol-page](../protocol-page/PRD.md). The list, search and registry: [protocols-page](../protocols-page/PRD.md).
