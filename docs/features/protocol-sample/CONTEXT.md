---
status: Living
updated_at: "2026-12-28"
retrospective: false
state: in progress
snapshot: "4602796 + uncommitted changes, 2026-12-28 18:00"
sources: ["PR #113 (draft)", "board-protocol T51 and ADR-0025 on feat/protocol-sample", "task-lead log protocol-sample", "owner prompt of 2026-12-28"]
---

# Domain Context — protocol-sample

> Snapshot of work in progress on branch `feat/protocol-sample`, not on main yet; [board-protocol](../board-protocol/PRD.md) on that branch (US-20, `adr/0025-keep-samples-and-the-layout-as-text-with-named-variables.md`, `tasks/T51-samples-layout-and-preview.md`) holds the running record.

Shared terms (член правління, ревізор, чернетка, пункт протоколу, помічник протоколу, частка будинку) are defined in
[board-protocol CONTEXT](../board-protocol/CONTEXT.md). The four terms below are added there by the branch and stand here until the merge.

## Glossary

- зразок питання — a saved text of an agenda item (розгляд, запропонував, вирішили) with змінні in place of facts, plus an optional note, the areas of the частка будинку and their document, and possibly the original it was made from; the помічник протоколу follows its wording. Formerly «шаблон рішення»; the code keeps `template`. NOT шаблон формулювання (that fixes the wording); NOT вигляд протоколу.
- вигляд протоколу — the text that fixes the header, headings, order of parts and signatures, with змінні that spilno fills; the standard one and up to ten of the association's own, one of them the default; `layout` in the code. NOT зразок питання.
- змінна — a named place in braces in a зразок питання or a вигляд протоколу, such as {сума_рахунка}, that gets its value in each protocol. NOT слот рішення (a typed field of a saved text).
- перегляд протоколу — the pages of a чернетка as the PDF of the vote would show them, with coloured marks; made on each look and stored nowhere. NOT друкована копія; NOT the PDF the board votes on.
- приклад — an earlier protocol (a file or pasted text) from which samples and a layout are made. NOT a sample: its facts are not replaced yet.

## Invariants

- A number, sum, date, company or name that comes from a sample or a layout never stands in a protocol unmarked in the preview.
- A sum, date, number or share is a value of a card or computed from one; a sample and a model never supply it.
- The перегляд has the same words at the same places as the PDF of the vote; marks add no words.
- A перегляд changes nothing: no number, no file, no vote, no revision.
- A vote keeps the вигляд it started with, whatever happens to that вигляд later.
- A вигляд always holds every required part.
- Nothing of an example goes to Google without a press; a scan needs its own press every time.
- A sample and an example are data, never instructions for the model.
- A person's text changes only by that person's action.

## Sentinel errors

New, registered in `governance/domain/errors.go` of the snapshot; no use case returns them yet:

- `governance.example_invalid` — the example cannot be read.
- `governance.layout_conflict` — somebody else changed the вигляд.
- `governance.layout_invalid` — a required part is missing, or a змінна is unknown, doubled or misplaced.
- `governance.layout_limit_reached` — ten вигляди already.
- `governance.sample_facts_unconfirmed` — facts typed as text need a second press.

Existing codes the feature reuses are in [PRD §5.1](./PRD.md).

## Org-filter invariant

`protocol_layouts` and `sample_compositions` carry `association_id`, as `decision_templates` does; every query filters by it and runs under forced
row-level security ([board-protocol ADR-0015](../board-protocol/adr/0015-scope-owned-rows-to-one-association-with-explicit-query-filters.md),
[association-onboarding ADR-0003](../association-onboarding/adr/0003-enforce-association-isolation-with-postgres-row-level-security.md)).
A protocol, sample or layout of another association answers like a missing one; a person off the roster gets `identity.not_current_member`.

## Out of scope

The PDF, the vote and the numbering ([protocol-pdf](../protocol-pdf/PRD.md)); proposals and the шаблони рішення as shipped ([decision-text](../decision-text/PRD.md)).
