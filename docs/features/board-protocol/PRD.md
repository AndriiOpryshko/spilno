---
status: Approved
owner: "Andrii Opryshko"
reviewers: ["Andrii Opryshko"]
updated_at: "2026-12-27"
feature_size: "L"
stage: "03"
ticket: ""
---

# PRD — board-protocol

> **Inputs (required):** [idea-brief](./idea-brief.md) · [CONTEXT](./CONTEXT.md)
> **Reference module:** `services/core/internal/governance` — board meeting entity (kind regular / extraordinary, held date, optional end and location, a quorum-required flag), validation that reports every broken field at once, "meeting not found"; no authorization and no lifecycle statuses yet.
> **External context channels used:** Project docs: `docs/adr/0001`–`0004` (bounded contexts: governance and finance are separate contexts; contracts live in finance) · Prototype UI: `apps/web/src/features/governance/` (commit 8ad3124: cases list, protocol draft, slot origin and status, advisory vs blocking warnings, readiness gate before printing).

## 1. Context

A board chair of a young association has produced 30+ board protocols in under two years, each assembled by hand from contracts, invoices and chat approvals. Post-signature corrections and re-votes have already happened; numbers in protocols have no link to their source, and nothing reminds the author of the charter, voting restrictions or prior decisions (idea-brief §2). The primary user is the головуючий — usually the chair, a volunteer and not a lawyer, sometimes a substitute — writing ~15-20 protocols a year; board composition changes from meeting to meeting (§3).

The association is under two years old and already has a correction on record; the app skeleton, a board-meeting record and a protocol-draft UI prototype already exist. Rollout is the author's own association first, with charter rules kept as data so neighbouring associations can follow (§4).

Committed approach (idea-brief §13): **Approach C, staged**. After the product owner's rescope of 2026-10-25, **Stage 1** is the assistant's draft and the keeping of the document. A член правління describes in a conversation what the protocol should decide and attaches the case documents for the meeting's agenda; the system proposes a protocol with recommended numbers, each linked to the case document it came from and unconfirmed until a person confirms or corrects it (US-12, US-09). Any current член правління reviews and edits the text in spilno. The board may run an informal попереднє голосування on the wording frozen as готовий до голосування, only to see what passes — it is not the meeting's vote and not a substitute for it (AC-41) — and may return the draft to чернетка and restart the poll as a new round. Marking готовий до підпису renders the print copy and reserves the protocol number; the board signs on paper, and a член правління uploads the signed scan with the meeting facts written on the paper, which locks the protocol; a draft that will not be signed is withdrawn as знятий з розгляду with a reason. Stage 1 lifecycle and its ACs: (none) → чернетка AC-26 · чернетка → готовий до голосування AC-30 · готовий до голосування → чернетка AC-05d · чернетка → готовий до підпису AC-14c · готовий до голосування → готовий до підпису AC-33 · готовий до підпису → чернетка AC-14b · готовий до підпису → підписаний AC-14 · чернетка / готовий до голосування / готовий до підпису → знятий з розгляду AC-35 / AC-36 / AC-37; refused: any change after lock AC-17, a poll vote outside готовий до голосування AC-32. **Stage 2** brings the deterministic checks with their overrides (quorum, majority, competence limit, source of every number as a blocking rule, finance cross-checks), charter rules with effective dates, locked шаблони формулювання, попередження and related чинні рішення, reading the signed scan, and the export for the ревізійна комісія (§3).

> **Amended 2026-12-28** by US-18 (AC-100, AC-102, AC-115): the Stage 1 lifecycle above is replaced. The vote starts with a preview PDF without a number; finishing it gives the number, makes the final PDF and moves the protocol to готовий до підпису; no number is reserved before that, and «Повернути до формування» releases it (AC-103).

Traceability and deliberate decisions:
- Reference module: the existing board-meeting record is the anchor the protocol hangs on; its "report every broken field at once" validation style carries over to drafts, roster and settings.
- Prototype: slot origin (system / document / human) and status (confirmed / needs review / not found); advisory notices never block, deterministic checks block printing — this PRD keeps that split for Stage 2.
- Decision override (superseded 2026-10-25): first release = Stage 1 + Stage 2, while idea-brief §13 locked Stage 1 only. The rescope below redraws Stage 1 instead.
- Decision override: conversational drafting with recommended numbers is in the first release and the size moved from M to L — this partly revives approach B (idea-brief §7, parked in §14 until 2+ associations and lawyer-reviewed templates) without waiting for its trigger. Rationale: it is how the author wants to work with the system; the reasons B was parked are excluded here — every recommended number waits for human confirmation (AC-21) and generated text holds no fact outside the slots (AC-28).
- Decision override (Stage 2 since 2026-10-25): deterministic блокуючі перевірки stop a draft from being marked готовий до підпису, while idea-brief §5/§14 rejected blocking — rationale: the rejection targets blocking on automated legal judgments; checks here are arithmetic against правила статуту, and an обхід блокування with a recorded reason keeps the emergency path open (AC-05b, AC-05c, AC-06, AC-12).
- Deliberate simplification (clarify-prd, 2026-10-24): the draft lifecycle and the signed scan get a naive first cut — an uploaded signed scan means the protocol was adopted (AC-14); reading the scan is Stage 2 (AC-14d); stricter rules can follow once the first protocols run through the system.
- Stage 1 rescoped by product owner, 2026-10-25: «суть — AI помічник, який складе чернетку, ну і саме ведення документу. Не обов'язково перевірки всякі робити на цьому етапі. Головне чернетка: я перевірив, може підправив; внутрішнє голосування чисто щоб глянути що заходить; можна вернутися назад у чернетку та перезапустити голосування. Потім я друкую, підписуємо і закидую скан.» Consequences: conversational drafting and pre-fill (US-12, US-09) move into Stage 1; blocking checks, overrides, dated rules, scan reading and the export move to Stage 2 (§3); any current член правління edits a draft (AC-03b dropped); withdrawal is in scope (US-13); a handwritten correction on the signed paper is recorded as a note and does not stop the lock (AC-15); the protocol number is reserved at the first print copy and never reused (AC-14c, AC-14b, AC-37).
- Protocol first, product owner, 2026-12-27: the work starts from the protocol, not from a справа. Documents live in one library of the association and are reused across protocols (US-14); «справа» leaves the interface, its data stays ([ADR-0019](./adr/0019-start-from-the-protocol-and-keep-documents-in-an-association-library.md)). The protocol page (US-15, [ADR-0020](./adr/0020-bind-values-in-the-decision-text-to-document-cards.md)) replaces the справа flow: AC-03, AC-03c, AC-09 and AC-43 say what is left of them; AC-26 is rewritten with task D (US-17).
- A model fills the card, product owner, 2026-12-27: Gemini reads a document only when a person presses a button, and its values reach the card only when a person saves them (US-16, [ADR-0021](./adr/0021-read-a-document-in-the-request-and-save-only-what-a-person-accepts.md)).
- A model writes the item, product owner, 2026-12-27: a little context, and the item is written as he would write it by hand. From the documents of an item, a comment and a saved template Gemini proposes all its texts; sums stay references to cards or arithmetic over them that spilno does; nothing enters the protocol without a press (US-17, [ADR-0023](./adr/0023-propose-the-item-texts-from-documents-comment-and-template.md)). It replaces the conversation of US-12.
- Samples instead of hints, product owner, 2026-12-28: a sample is a text shaped like a real protocol with named variables, for an item and for the layout of the whole protocol, written by hand or made from an example, scans included; a text may hold tables; the whole protocol is seen while the texts are written (US-20, [ADR-0025](./adr/0025-keep-samples-and-the-layout-as-text-with-named-variables.md)). «Шаблон рішення» becomes «зразок питання».

## 2. Goals

- A член правління gets a printable protocol by reviewing and correcting a draft the system proposed from a conversation and the case documents, instead of assembling it; no number the system proposed reaches print without a person's confirmation (Stage 1).
- Any current член правління finds a past decision with its signed copy, meeting facts, poll history and cited documents in the реєстр протоколів, instead of searching chats (Stage 1).
- Quorum and majority are computed from the roster and правила статуту in force on the meeting date, and the головуючий is reminded of required wording, possible personal interest and related чинні рішення — without the system making legal judgments (Stage 2).

## 3. Non-goals

> **Amended by [association-onboarding](../association-onboarding/PRD.md) (2026-11-10):** the bullet on onboarding other associations no longer holds: associations are connected through an application reviewed by the оператор, and an association's data is scoped by its id in the path.

- General-meeting protocols and co-owner e-voting — covered by existing services (idea-brief §5).
- Running the vote in the system (live meeting, remote participation, written polls, signing inside the system) — the vote and signing happen outside; the in-system попереднє голосування is an informal internal poll, labelled as not the meeting's vote and not a substitute for it (AC-41), and the signed result is accepted as a scan.
- Access for co-owners or the ревізійна комісія, and onboarding other associations — the first release serves one association (records carry the association, but there is no multi-association scope) and its current board (idea-brief §5). **Amended 2026-12-27:** the ревізор has read access ([repo ADR 0007](../../adr/0007-one-association-per-installation-by-default.md)).
- Legal advice or interpretive blocking — only deterministic checks block, and those come in Stage 2; anything needing interpretation is a попередження (idea-brief §5).
- Files signed with a qualified electronic signature, and checking who signed — the first release accepts signed scans only; the uploader enters the meeting facts written on the paper (AC-14). Signature upload and validation come later.
- The autonomous part of approach B — the system never confirms a number, removes a member from a vote or blocks on its own interpretation; approach B stays parked (idea-brief §14).
- **Deferred to Stage 2** (product owner, 2026-10-25: Stage 1 is the assistant's draft and keeping the document; the legal checks stay with the board on paper, as today). The ACs keep their ids and text in §5 «Deferred to Stage 2»:
  - Blocking checks and overrides — quorum and majority (AC-05, AC-05b, AC-05c, AC-06), attendance and non-voting rules (AC-07, AC-08), competence limit (AC-11), override with a reason (AC-12, AC-12b, AC-13) — why: they need the charter answers in §8 and would stop the first protocols on missing data.
  - Source of truth as a blocking rule — a number without a confirmed source document (AC-10, AC-27) — why: in Stage 1 every number shows its source document as a visible link and only the system's proposals need a person's confirmation (AC-21).
  - Charter rules and roster with effective dates and rule-change references (AC-01, AC-02b, AC-02c), and snapshots of rules and documents on a locked protocol (AC-17b) — why: Stage 1 stores only the current rules in the association settings (AC-42).
  - Reading the signed scan (AC-14d) — why: the uploader enters the facts from the paper.
  - The export package for the ревізійна комісія (US-08, AC-20) — why: comes together with the commission's own access.
  - Revoking or replacing a чинне рішення through a reference (AC-17c), required wording, warnings and related decisions (US-10, US-11, AC-23, AC-23b, AC-24, AC-25, AC-25b) — why: Stage 2 as before.
  - Dropped, not deferred: only the головуючий edits a draft (AC-03b) — product owner: any current член правління edits (AC-29).

## 4. User stories

### US-01: Maintain roster and association settings  _(Stage 1)_
**As a** член правління
**I want** to record the board roster with each member's term, and the association settings — the meeting form the charter allows, who signs the protocol, the current правила статуту and the number the protocol register continues from
**So that** drafts show the roster in force on the meeting date and every print copy carries the meeting form and signers (rules and шаблони формулювання with effective dates: Stage 2)

### US-02: Open a protocol draft from a case  _(Stage 1)_
**As a** член правління
**I want** a protocol draft for a board meeting built from one or more справи, with its agenda items, that any current член правління can edit
**So that** the protocol is built from the documents that justify it

> Since 2026-12-27 a protocol starts from its date, not from a справа: see US-15.

### US-03: Run an informal preliminary poll  _(Stage 1)_
**As a** член правління
**I want** to freeze the current wording as готовий до голосування, have every member cast their own informal попереднє голосування on each agenda item, and return the draft to чернетка and restart the poll as a new round
**So that** we see what passes before printing, without it counting as the meeting's vote

### US-04: Link every number to a case document  _(Stage 1)_
**As a** член правління
**I want** every amount, counterparty and джерело коштів in a decision to show the case document it came from as a link, and to be told when that document gets a newer version
**So that** any number in the protocol can be traced to its source later (a block on a number without a source: Stage 2)

### US-05: Resolve blocking checks before locking  _(Stage 2)_
**As a** член правління
**I want** to see every блокуюча перевірка before locking, and record an обхід блокування with a reason when an emergency requires it
**So that** I don't lock an invalid protocol by accident and am never stuck

### US-06: Print and lock the protocol with its signed copy  _(Stage 1)_
**As a** член правління
**I want** to mark the final protocol готовий до підпису to render the print copy with a reserved number, sign it on paper, and upload the signed scan with the meeting facts written on it to lock it
**So that** the реєстр протоколів holds the legally meaningful copy and the text can no longer change

> **Amended 2026-12-28** by US-18 (AC-102, AC-115): the print copy is made by finishing the vote, which also gives the number; none is reserved.

### US-07: Find a past decision with its basis  _(Stage 1)_
**As a** член правління
**I want** to search the реєстр протоколів and open a decision with its signed copy, meeting facts, poll history and cited documents
**So that** I can answer an auditor or a co-owner within a minute

> **Amended 2026-12-28** by US-19: the реєстр протоколів is the tab «Підписані рішення» of the page «Протоколи».

### US-19: Find any protocol on one page  _(Stage 1)_
**As a** член правління
**I want** one page «Протоколи» that lists every protocol and the signed decisions, with the same search
**So that** I find a protocol in any state without knowing which of two menu entries holds it

### US-08: Export a protocol for the audit commission  _(Stage 2)_
**As a** член правління
**I want** to export a locked protocol with its signed copy and cited case documents as one package
**So that** the ревізійна комісія can check it without access to the system

### US-09: Pre-fill decision slots from documents  _(Stage 1)_
**As a** член правління
**I want** слоти рішення pre-filled from the case documents and marked unconfirmed until a person confirms each one
**So that** I don't copy sums and names by hand, and nothing unconfirmed slips into a printed protocol

### US-10: Use the required wording template  _(Stage 2)_
**As a** головуючий
**I want** an agenda item of a type that has a шаблон формулювання to use that fixed wording, with only its slots editable
**So that** wording the law or charter requires is never changed by accident

### US-11: See warnings and related decisions  _(Stage 2)_
**As a** головуючий
**I want** to see попередження (possible personal interest, relevant charter clauses) and related чинні рішення alongside the draft, each linked to its source
**So that** I'm reminded of what I may not know or remember, and decide myself

### US-12: Draft a protocol through a conversation  _(Stage 1)_
> **Replaced since 2026-12-27** by US-17: a comment and a button instead of a conversation.

**As a** член правління
**I want** to describe in a conversation what the protocol should decide, attach case documents, get a proposed protocol with recommended numbers, and refine it through the conversation or by hand
**So that** I review and correct a protocol instead of assembling it

### US-13: Withdraw a draft that will not be signed  _(Stage 1)_
**As a** член правління
**I want** to close a draft as знятий з розгляду with a reason
**So that** abandoned proposals do not hang open and the history of what was proposed stays

### US-14: Keep documents in one library with a confirmed card  _(Stage 1)_
**As a** член правління
**I want** to upload an estimate, invoice, contract or act once, fill in its card beside the document, confirm its sum, and delete a document uploaded by mistake
**So that** any protocol can rest on it, and only sums a person checked reach a decision

### US-15: Make a protocol on one page  _(Stage 1)_
**As a** член правління
**I want** to start a protocol with a date, add its items and documents, and write each decision with the sums taken from confirmed cards, all on one page
**So that** I never prepare a справа first, and a sum in the text always agrees with its document

### US-16: Let a model fill the card from the document  _(Stage 1)_
**As a** член правління
**I want** a model to read an estimate, invoice, contract or act and fill in the card form beside it
**So that** I check values against the document instead of typing them, and nothing I did not accept reaches a protocol

### US-17: Get the texts of an item proposed  _(Stage 1)_
**As a** член правління
**I want** to link documents to an item, say in a line what it is about, pick a template or let the model pick one, and get the item written the way I write it by hand
**So that** I check and correct a protocol instead of assembling it, and its sums still come from the documents

### US-18: Finish a protocol, vote on it and print it  _(Stage 1)_
**As a** член правління
**I want** the board to vote on a finished protocol in spilno and then get it as a numbered PDF
**So that** everybody votes on and signs the text and sums I confirmed, and numbers go to finished protocols

### US-20: See the whole protocol and shape it by samples  _(Stage 1)_
**As a** член правління
**I want** samples of items and of the whole protocol, written by me or made from an old protocol, and the finished page beside the text I work on
**So that** a new protocol looks like the ones the board already signs, and I see it before anybody votes

## 5. Acceptance criteria

### AC-42 (US-01) — domain invariant

> **Amended 2026-12-28** by AC-115: the PDF does not print who signs the protocol from the settings; it has a signature line for every member of the board.
**Given** an association whose settings do not yet hold the meeting form the charter allows for the board, who signs the protocol, or the number the protocol register continues from
**When** a член правління asks for the first protocol draft
**Then** the system refuses, names every missing setting at once and links to the settings; once they are saved, every print copy shows the meeting form and the signers from the settings, and in Stage 1 they block nothing by being compared with the protocol

> **Amended 2026-12-27** ([repo ADR 0008](../../adr/0008-the-admin-configures-the-installation-in-the-browser.md)): the installation's admin saves the settings too (AC-83).

### AC-83 (US-01) — authorization
**Given** an installation that serves one association and its admin, who is not on the board
**When** they save the association settings
**Then** the settings are saved as for a член правління, the revision names no author, and a protocol or a document they try to create or change is still refused (`identity.board_only`)

### AC-98 (US-14, US-15) — happy path (required fields are marked)

> **Amended 2026-12-28:** the page numbers of a split and the decision template form are marked too; the card, its sums, an agenda item and a decision text have no mark, as the server refuses no empty field there ([association-onboarding AC-48](../association-onboarding/PRD.md)).

**Given** the «Новий протокол» dialog, the meeting dialog or the upload of a document
**When** a член правління fills it in
**Then** the date of the meeting, not the головуючий, and the file have a visible «*», are read to assistive technology as required, and the form shows «* обов'язкове поле»; while nothing can be uploaded, the upload has neither the mark nor the note

### AC-02 (US-01) — error
**Given** a член правління adding a person to the board roster
**When** they save the entry without a term start, or with a term end before the term start
**Then** the system rejects the entry and names every missing or inconsistent field at once

### AC-26 (US-17) — happy path

> **Rewritten 2026-12-27** (task D): it described a conversation that made a draft from a справа.
**Given** an item of a чернетка with an estimate, an invoice, a contract or an act, or with no document but with «Ваш опис»
**When** a член правління presses «Запропонувати текст»
**Then** within 60 seconds the item shows a proposal in Ukrainian with «Розгляд», «Запропонував» and «Вирішили», and a name when the item has none; it follows the comment and the template; the (i) beside the button says that the files of the item, their cards, the comment, the texts and the templates go to Google, and advises not to link files with data of co-owners. Without the press nothing is sent

### AC-03 (US-02) — traceability
**Given** a protocol draft
**When** a член правління opens it
**Then** the draft shows the meeting date, the головуючий, the board roster in force on that date, and its items with the documents each rests on (AC-58)

### AC-03c (US-02) — happy path

> **Replaced on screen 2026-12-27** by AC-55 and AC-57: items are added on the protocol page. One meeting still has at most one open protocol.
**Given** a board meeting that already has a protocol draft
**When** a член правління opens a draft for the same meeting from another справа, or asks for one in the conversation
**Then** the system adds the справа as a new agenda item to the existing draft instead of opening a second one, and no lifecycle rule blocks adding items while it is a draft

### AC-43 (US-02) — domain invariant

> **Off the screen since 2026-12-27** (US-15): a справа can no longer be deleted in the interface. The rule stays in the API, and a справа with a document that any protocol item uses is not deleted either.
>
> **Amended 2026-12-28** ([repo ADR 0010](../../adr/0010-keep-the-history-of-changes-in-governance.md)): the history of changes keeps the names and card changes of the deleted documents for 3 years ([association-onboarding AC-55](../association-onboarding/PRD.md)).
**Given** a справа a член правління created by mistake or no longer needs
**When** they delete it and confirm
**Then** the справа and its documents disappear from spilno and its files go to the trash of the association's Google Drive; a справа that a protocol of any state was started from is not deleted, and the system says why

### AC-44 (US-02) — domain invariant

> **Amended 2026-12-28** by AC-100: a чернетка holds no number; a PDF, also a voided one, or a poll round stops the deletion.
**Given** a чернетка a член правління opened by mistake or for a trial
**When** they delete it and confirm
**Then** the чернетка is gone for good with its text, values and conversation, while its meeting, справи and documents stay; a protocol that left чернетка, took a number or had a poll round is not deleted, and the system says why (such a draft is closed as знятий з розгляду, US-13)

### AC-29 (US-02) — happy path
**Given** a draft for a meeting whose головуючий is another member
**When** a current член правління rewords a sentence of the draft in spilno
**Then** the system keeps the new wording with its author and time, and every slot keeps its value and source; any current член правління may edit a draft, not only the головуючий

### AC-04 (US-02) — error
**Given** a член правління working on a protocol draft
**When** the draft has no agenda item, or an agenda item without a subject
**Then** the system does not let the draft be marked готовий до підпису and names every missing part at once

### AC-30 (US-03) — happy path

> **Amended 2026-12-27** by AC-102: the vote starts with the PDF, so nothing in it is unconfirmed.
**Given** a draft in чернетка
**When** a член правління starts the попереднє голосування
**Then** the current wording is frozen as round 1 (or as the next round after a return to draft), the draft is готовий до голосування, and every current член правління sees it with the label of AC-41; slots still unconfirmed are shown as unconfirmed and do not prevent the poll

### AC-31 (US-03) — happy path
**Given** a draft готовий до голосування, round 1, and a board of 5
**When** 3 members cast "for", 1 casts "against" and 1 abstains on an item
**Then** the system shows the round-1 tally for the item with each member and time, labelled as informal (AC-41), and gives no verdict on quorum, majority or adoption

### AC-41 (US-03) — legal competence
**Given** a draft готовий до голосування, or a protocol whose drafts had poll rounds
**When** any member views the poll, its tally, the print copy or the protocol in the реєстр протоколів
**Then** the poll is labelled "Попереднє внутрішнє опитування правління — не є голосуванням засідання і не замінює його"; its tallies never appear on the print copy, never pre-fill the meeting facts entered at lock (AC-14), and appear in the реєстр протоколів only as the draft's history

### AC-05d (US-03) — domain invariant

> **Amended 2026-12-28** by AC-103, AC-101 and AC-116: outside чернетка the text is not edited, and the way back is «Повернути до формування»; only the number and the date change in готовий до підпису.
**Given** a draft frozen as готовий до голосування, round 2, on which 2 members have already voted
**When** a член правління changes a slot or the text, or chooses «повернути в чернетку»
**Then** the draft returns to draft, round 2 is closed with its votes kept for history and no longer counted, and starting the poll again opens round 3 with no votes (AC-30)

### AC-05e (US-03) — authorization
**Given** a член правління casting a попереднє голосування
**When** they try to cast or change another member's vote
**Then** the system refuses: each member casts and changes only their own vote

### AC-32 (US-03) — domain invariant
**Given** a draft in чернетка or готовий до підпису, or a protocol that is locked or знятий з розгляду
**When** a член правління tries to cast a poll vote
**Then** the system refuses and says the poll is open only while the draft is готовий до голосування

### AC-09 (US-04) — domain invariant

> **For sums taken from a card** AC-60 and AC-61 replace this since 2026-12-27: the text reads the card itself, confirmed or not, not a copy of the sum. The return to чернетка applies once a protocol can leave it (task E).
**Given** an amount slot the system proposed from a document of the справа and a person confirmed
**When** that document is changed, or a member adds a newer version of it to the справа (a revised estimate, an amendment to the contract)
**Then** the system marks the proposed text and the slots that cited it as needing review, shows the confirmed value next to the value in the current document, and no longer counts the slot as confirmed (AC-21); like any change, this returns a draft готовий до голосування or готовий до підпису to draft (AC-05d, AC-14b)

### AC-21 (US-09) — domain invariant

> **For sums taken from a card** AC-60, AC-64 and AC-85 say it since 2026-12-27: a value is confirmed once, on the card. The rule stays for слоти рішення entered earlier.
**Given** a справа with a contract stating the total amount and the counterparty
**When** the system proposes the draft for it
**Then** the amount and counterparty slots are pre-filled, each marked "from document, unconfirmed" with the quoted fragment and a link to the document; they become confirmed only when a член правління confirms or corrects them, and the draft cannot be marked готовий до підпису while any of them is unconfirmed

### AC-22 (US-09) — happy path

> **Since 2026-12-27** AC-88 says which sum a proposal takes; this rule is its default when the comment does not tell.
**Given** a справа whose documents state different amounts for the same works (with and without VAT, an estimate superseded by a newer one, an advance and the full amount)
**When** the system pre-fills the amount slot
**Then** it recommends the final amount billed — from the document with the latest document date (not upload date) that states the full cost of the works, VAT included, or the amount payable for a contractor who is not a VAT payer; with no invoice yet, from the latest estimate or contract — marks it unconfirmed, and lists the other values with their documents so the член правління sees them before confirming

### AC-28 (US-12) — domain invariant

> **Replaced 2026-12-27** by AC-85 and AC-87: a fact in the text of a model is reported to the person, it does not become a слот рішення.
**Given** a proposed draft with confirmed слоти рішення
**When** the system writes or rewrites the connecting text of a decision, including after a change asked for in the conversation
**Then** the text holds no amount, date, document reference, name or count that is not one of the decision's слоти рішення (amount, counterparty, джерело коштів, document reference with its number and date, term or date, person, votes, неучасть у голосуванні) or a meeting fact from the meeting record (meeting date, головуючий); members present and vote counts stay blank fields on the print copy and are entered from the signed paper with the scan (AC-14); a requested change that would add one becomes a new slot to confirm instead

### AC-28b (US-12) — domain invariant

> **Since 2026-12-27** a proposal changes no value at all (AC-84). The rule stays for слоти рішення entered earlier.
**Given** a слот рішення a член правління has already confirmed
**When** a change asked for in the conversation would alter its value
**Then** the system does not overwrite it: it shows the new value next to the confirmed one and marks the slot as needing review until a член правління confirms one of them

### AC-14c (US-06) — happy path

> **Replaced 2026-12-28** by AC-102 and AC-115: the board votes on a PDF without a number; finishing the vote gives the number.
**Given** a draft in чернетка with every slot the system proposed confirmed or corrected by a person
**When** a член правління marks it готовий до підпису
**Then** the system freezes the text and renders a PDF print copy with the meeting date, the meeting form and the signers from the settings (AC-42) and blank fields for members present and the vote count per item, to fill in by hand at the meeting; a protocol without a number takes the next number of the реєстр протоколів (one sequence, no duplicates), printed on the copy

### AC-33 (US-06) — happy path

> **Replaced 2026-12-28** by AC-115.
**Given** a draft готовий до голосування, round 2, with every proposed slot confirmed
**When** a член правління marks it готовий до підпису
**Then** the draft is готовий до підпису with its print copy and number as in AC-14c, round 2 is closed with its votes kept for history, and the print copy carries no poll result

### AC-14b (US-06) — domain invariant

> **Replaced 2026-12-28** by AC-103: a return releases the number.
**Given** protocol No 14 marked готовий до підпису with a rendered print copy
**When** a член правління changes a slot or the text, or chooses «повернути в чернетку»
**Then** the system returns it to draft, marks the print copy void and keeps it in the history, tells them that copies printed earlier must not be signed, and the protocol keeps No 14 for its next print copy; a number, once taken, is never given to another protocol, so the register may have gaps

> **Amended 2026-12-28** by AC-114: the реєстр протоколів shows no gap rows, and a знятий з розгляду protocol is shown without a number; numbering itself is specified by the work on the protocol number (US-18, PR #109).

### AC-14 (US-06) — happy path
**Given** a protocol marked готовий до підпису, printed and signed on paper at the meeting
**When** a член правління uploads the signed scan and enters the meeting facts written on the paper — members present, the vote count per agenda item, and whether the paper carries handwritten corrections
**Then** the system locks the protocol and adds it to the реєстр протоколів with the signed scan and the meeting facts, who entered them and when, and the text can no longer be edited; who actually signed, quorum and majority are not checked by the system in Stage 1

### AC-34 (US-06) — error
**Given** a protocol marked готовий до підпису
**When** a член правління uploads the signed scan without members present or without a vote count for every agenda item
**Then** the system does not lock it, names every missing fact at once, and the protocol stays готовий до підпису

### AC-15 (US-06) — domain invariant
**Given** a член правління uploading the signed copy
**When** they report that the paper copy carries handwritten corrections
**Then** the system requires a note describing each correction, keeps it with the scan, locks the protocol as in AC-14, and shows the note next to the frozen text in the реєстр протоколів; the frozen text is not changed, and the signed paper with its corrections prevails

### AC-40 (US-06) — domain invariant

**Given** a draft in чернетка or готовий до голосування
**When** a член правління tries to upload a signed copy
**Then** the system refuses and says the protocol must first be marked готовий до підпису and printed

### AC-16 (US-06) — authorization
**Given** a person whose board term has ended, and a draft they worked on while in office
**When** they try to upload its signed copy
**Then** the system refuses: only a current член правління may lock a protocol, and each such action is recorded with its author

### AC-17 (US-06) — domain invariant
**Given** a locked protocol in the реєстр протоколів
**When** any член правління tries to change its text, meeting facts or signed copy
**Then** the system refuses and explains that a locked protocol changes only through a new board decision that references it

### AC-18 (US-07) — happy path

> **Amended 2026-12-28** by AC-107 and AC-109: the search of the реєстр is on the tab «Підписані рішення»; the tab «Усі» has the same search.

**Given** 30 locked protocols in the реєстр протоколів
**When** a член правління searches by counterparty, amount (exact or a from–to range), subject or date (a period)
**Then** the system lists the matching decisions and opens each with its signed copy, meeting facts, cited documents and poll history labelled as informal

### AC-19 (US-07) — authorization

> **Amended by [association-onboarding](../association-onboarding/PRD.md):** the check is made against the roster of the association in the path; a person who is not a current член правління of it, or whose association does not exist, gets the same `identity.not_current_member`.
> **Amended 2026-12-27** ([repo ADR 0007](../../adr/0007-one-association-per-installation-by-default.md)): a current ревізор and the installation's admin read; their refused changes answer `403 identity.board_only`.
**Given** a person whose board term has ended, or who was never a член правління
**When** they try to open the реєстр протоколів or a справа
**Then** the system denies access and does not reveal whether any protocol or case exists

### AC-107 (US-19) — happy path
**Given** a current член правління
**When** they open «Протоколи»
**Then** the menu and the command search (⌘K) have «Протоколи» and no «Реєстр протоколів»; the page has the tab «Усі», every protocol newest first, and the tab «Підписані рішення», the реєстр протоколів with its decisions of signed protocols

### AC-108 (US-19) — happy path
**Given** an address kept from before
**When** somebody opens the old address of the реєстр or of a signed protocol
**Then** the реєстр address leads to the tab «Підписані рішення»; a signed protocol keeps its address, and its breadcrumb and «До реєстру» lead to that tab

### AC-109 (US-19) — happy path
**Given** the tab «Усі»
**When** a член правління searches by counterparty, subject, sum (from–to) or meeting date (from–to)
**Then** a protocol is listed when one of its agenda items meets all the conditions together; the form is one for both tabs, and typed and applied values stay when the tab is switched; «Новий протокол» asks the server for the chosen date, so it warns about an open protocol of that date whatever the filters show and however old it is; when that check fails it says so, and it never refuses

### AC-110 (US-19) — domain invariant
**Given** protocols in different states
**When** a search runs on «Усі»
**Then** a підписаний protocol is matched by its values in the реєстр, which a later change of a card does not move. Every other state, a withdrawn one included, is matched by the Kyiv date of the meeting, the latest wording of the item's name, and the latest card of the newest version of one document linked to that item, where the counterparty and the sum are met together. The sum is the card's «Сума до сплати» with ПДВ, confirmed or not; a card without it meets no sum bound; computed sums and shares (AC-85, AC-86) are not searched themselves, the sums of their cards are. A draft without items is found by the date alone

### AC-111 (US-19) — error
**Given** a search with a "from" above its "to", for the sum or for the date
**When** it is sent from either tab
**Then** it is refused as `governance.search_invalid`, every broken filter is named, and the typed values stay; a counterparty or subject with a NUL byte or invalid UTF-8 is refused the same way, by both searches

### AC-112 (US-19) — authorization
**Given** the search and the two tabs
**When** they are used
**Then** they read what the person could read before: a current член правління, the ревізор and the installation's admin, and nothing of another association; in a вимкнене ОСББ «Усі» stays unavailable and «Підписані рішення» readable; typed text is not put into the page's address in the browser, a log, a span or a metric; the proxy's error log keeps no query string

### AC-113 (US-19) — happy path
**Given** the tab «Усі», where the filter «Статус» says «Усі статуси»
**When** a член правління chooses чернетка, готовий до голосування, готовий до підпису, підписаний or знятий з розгляду
**Then** only protocols in that state are listed, and the search filters apply together with it (AND); the choice stays when the tab is switched and does not change «Підписані рішення»; the warning of «Новий протокол» does not depend on it (it asks the server for the chosen date, AC-109)

> **Amended 2026-12-28** by AC-115: finishing the vote makes a protocol готовий до підпису, so the filter offers that state too.

### AC-114 (US-19) — domain invariant
**Given** a protocol знятий з розгляду
**When** it is shown on «Усі», in the command search (⌘K) or on its own page
**Then** it stays there without a number (`number` is null in `listProtocols` and `getProtocol`), and «Підписані рішення» has no row for it; what is stored does not change

> **Amended 2026-12-28** by AC-37: a withdrawn protocol holds no number either; «what is stored does not change» is about showing it.

### AC-35 (US-13) — happy path
**Given** a draft in чернетка that the board decided not to pursue
**When** a член правління closes it as знятий з розгляду with the reason "управляюча компанія відкликала кошторис"
**Then** the draft is знятий з розгляду with its справи and versions kept, and takes no protocol number

### AC-36 (US-13) — happy path
**Given** a draft готовий до голосування whose poll did not gather support
**When** a член правління closes it as знятий з розгляду with the reason "не набрано підтримки, переглянути кошторис"
**Then** the draft is знятий з розгляду, keeps its справи, versions and poll rounds, is never printed, and takes no protocol number

### AC-37 (US-13) — happy path

> **Amended 2026-12-28** (product owner): a withdrawn protocol does not hold a number («якщо знятий з розгляду - він не резервує номер»); No 14 is free for the next protocol.
**Given** protocol No 14 готовий до підпису that was printed but not signed
**When** a член правління closes it as знятий з розгляду with the reason "не підписано на засіданні"
**Then** the protocol is знятий з розгляду, its frozen text and print copy are kept as never signed, and it keeps No 14, which is never given to another protocol

> **Amended 2026-12-28** by AC-114: no screen or API answer shows a number for the withdrawn protocol, and the реєстр протоколів has no row for it, and it holds none (the amendment above); numbering itself is specified by the work on the protocol number (US-18, PR #109).

### AC-38 (US-13) — domain invariant
**Given** a locked protocol
**When** a член правління tries to close it as знятий з розгляду
**Then** the system refuses and offers a new board decision that revokes or corrects it

### AC-39 (US-13) — domain invariant
**Given** a draft знятий з розгляду
**When** a член правління tries to edit it or start a poll on it
**Then** the system refuses and offers to start a new draft copied from it

### AC-45 (US-14) — happy path
**Given** a current член правління of an association with connected storage
**When** they upload a PDF, JPEG or PNG of up to 20 MB in «Документи»
**Then** the document belongs to the association and to no справа, appears first in the library and its card opens with empty fields; a file of another kind, an empty one or one over the limit is refused with the reason and nothing is stored

### AC-46 (US-14) — happy path
**Given** documents uploaded into справи before the library existed
**When** a член правління opens «Документи»
**Then** the latest version of each is listed with the library's own documents, opens with an empty card and its earlier versions, and the справа still shows it

### AC-47 (US-14) — domain invariant
**Given** a document with a filled card
**When** a член правління uploads a new version of it
**Then** the library lists the new version only, and the earlier one opens from it with its card as it was, read-only; the new card starts with the type, number, counterparty, subject, term and description of the earlier one, while its date and amounts are empty and nothing is confirmed; a new version or a card change on a version that is already replaced is refused

### AC-48 (US-14) — happy path
**Given** the card of a document
**When** a член правління saves the type, number, date, counterparty, subject, term, amounts and their own description
**Then** the values are kept with the author and time of every change; any field may stay empty, and a value that is too long or a negative amount is refused, naming every broken field at once

### AC-49 (US-14) — domain invariant

> **Amended 2026-12-27** (product owner): one sum is typed and confirmed, not three fields one by one.
**Given** the card of a document
**When** a член правління types «Сума до сплати», ticks or leaves «У сумі є ПДВ 20%», and presses «Підтвердити»
**Then** with the box ticked «ПДВ» is a sixth of the sum, rounded to the kopiyka with a half going up, «Без ПДВ» is the sum less «ПДВ», and both are shown before saving; without it only «Сума до сплати» is stored; «Ввести вручну» opens the three amounts for another rate or rounding, and a stored card that fits neither of the two cases opens that way, so opening a card rewrites nothing; one «Підтвердити» confirms everything shown, with who and when, all or nothing, and is inactive with the reason on (i) while the sums do not add up; changing an amount later drops its confirmation and leaves the others; an empty amount needs no confirmation

### AC-50 (US-14) — domain invariant
**Given** a card
**When** its amounts are saved or confirmed
**Then** the document is «Підтверджено» only when every amount present is confirmed and, with all three present, «Без ПДВ» + «ПДВ» = «Сума до сплати» to the kopiyka; a difference is shown as a sum and keeps the document at «Перевірте суми»; with an amount missing nothing is compared and, in «Ввести вручну», the screen says so; a saved card without amounts is «Без сум», a document without a card is «Заповніть картку»

### AC-51 (US-14) — error
**Given** two члени правління with the same card open
**When** the second one saves or confirms after the first one's change
**Then** the system refuses, keeps the first change, and tells the second one to reload; what they typed stays on the screen

### AC-52 (US-14) — authorization
**Given** a person who is not a current член правління of the association, or a document of another association
**When** they list, open, upload, save or confirm
**Then** the system refuses as in AC-19, or answers that there is no such document, without saying that it exists elsewhere

### AC-53 (US-14) — happy path
**Given** a library with documents of several types
**When** a член правління searches by part of a file name, number or counterparty, picks a type, or asks for «Лише непідтверджені»
**Then** only matching documents are listed, newest first and page by page; «Лише непідтверджені» lists «Заповніть картку» and «Перевірте суми»; an empty result says so

### AC-54 (US-14) — happy path
**Given** the card of a PDF, JPEG or PNG
**When** a член правління opens it on a wide screen
**Then** the document is shown beside the fields; when it cannot be shown or the storage does not answer, the screen says so, and the card stays usable with a download link

### AC-55 (US-15) — happy path
**Given** a current член правління of an association with filled settings (AC-42)
**When** they press «Новий протокол», give the meeting date and, if known, the головуючий
**Then** a чернетка with one empty item opens at once; the date is required, the головуючий may be added later and must sit on the board on that date; when another open protocol has the same date the window says so with a link and does not stop them; when that check fails it says so

### AC-56 (US-15) — domain invariant
**Given** a чернетка
**When** a член правління changes its meeting date or головуючий
**Then** the page, the roster in force and every date or name taken from the meeting in the text show the new ones; a головуючий who is not on the board on the new date is refused at that field; outside чернетка neither can be changed

### AC-57 (US-15) — happy path
**Given** a чернетка
**When** a член правління adds an item, names it, or deletes one and confirms
**Then** the items are numbered in order without gaps; a deleted item goes with its text and description, while its documents stay in «Документи»

### AC-58 (US-15) — happy path
**Given** an item of a чернетка
**When** a член правління uploads a document into it or picks several from «Документи»
**Then** the item lists each with its type, number, counterparty, «Сума до сплати» and state, always in the newest version; one document may serve several items and protocols, and picking it twice for one item changes nothing; the library and the card show the protocols that use it; when the upload succeeds but the link does not, the document stays in the library and the page says so

### AC-59 (US-15) — happy path
**Given** an item with a document
**When** a член правління writes «Ваш опис» and the decision text and inserts a sum, number, date or counterparty from the card, or the meeting date or головуючий
**Then** the text shows the inserted value as a marked value that cannot be typed over, and keeps its author and time; a value is offered as soon as the current card of the newest version has it, confirmed or not; a save made after someone else's change is refused and what was typed stays on the screen

### AC-60 (US-15) — domain invariant

> **Amended 2026-12-27** (product owner): the text no longer keeps the last confirmed sum.
**Given** a text with a value from a document
**When** its card is changed, or the document gets a new version
**Then** the text shows at once the value of the current card of the newest version; while that card is «Перевірте суми» its sums in the text are marked «не підтверджено» and «Перед PDF» blocks with a link to the card, so an unconfirmed sum never reaches a PDF; a value the card does not have is shown as missing and «Перед PDF» names it; a new version starts without sums, and the old sum is not carried over

### AC-61 (US-15) — domain invariant
**Given** a sum in a saved text of a чернетка
**When** the sum on the current card differs from the one the card had when the wording was saved, or is missing
**Then** every чернетка that uses the document says on the item «було X, стало Y», or «було X» while the value is missing, until the item's text is saved again

### AC-62 (US-15) — domain invariant
**Given** a sum in the text of a чернетка
**When** a член правління changes it from the protocol
**Then** a window shows the sum of the document as its card does (AC-49: «Сума до сплати», «У сумі є ПДВ 20%», «Ввести вручну»), warns to check the sum in the document and says what it was, links to the document, and names the other protocols that use it; «Зберегти» writes the change to the document's card and one «Підтвердити» confirms it, and the text follows as in AC-60 and AC-61; closing the window changes nothing

### AC-63 (US-15) — error
**Given** a document whose value is in the item's text
**When** a член правління removes it from the item
**Then** the system refuses and asks to remove its values from the text first; a document that is not in the text is removed from the item only and stays in «Документи»

### AC-64 (US-15) — domain invariant

> **Amended 2026-12-27** by AC-102: «Підготувати PDF» becomes «Сформувати PDF і почати голосування» and works.
**Given** a чернетка
**When** a член правління opens it
**Then** «Перед PDF» names everything that is missing at once: no головуючий, no items, an item without a name or text, a document without a card or with unconfirmed sums, a value that is missing; the list stops only the PDF, never editing or saving; until printing exists (task E) «Підготувати PDF» is inactive and its (i) says why

### AC-65 (US-15) — domain invariant
**Given** a decision text
**When** a sum in гривні is typed by hand instead of inserted from a card (a number directly before «грн», «гривень», «гривні» or «₴»; other wordings are not recognised)
**Then** it is highlighted and «Перед PDF» advises to insert it from a card, but it does not block the PDF

### AC-66 (US-15) — domain invariant
**Given** protocols and справи made before this page
**When** a член правління opens «Протоколи» and «Документи»
**Then** every protocol is listed and opens on the new page; an item of an open protocol that came from a справа keeps its name and has the newest version of each document of that справа; values entered earlier are shown read-only; «Справи» are gone from the menu, their old addresses lead to «Документи», and no справа, document or file is deleted

### AC-67 (US-15) — authorization
**Given** a person who is not a current член правління, or a protocol, item or document of another association
**When** they create, open or change a protocol or link a document
**Then** the system refuses as in AC-19, or answers that there is no such record, without saying that it exists elsewhere

### AC-68 (US-14) — domain invariant

> **Amended 2026-12-28** ([repo ADR 0010](../../adr/0010-keep-the-history-of-changes-in-governance.md)): the versions and cards are removed, and the history of changes keeps the file name and the card changes for 3 years ([association-onboarding AC-55](../association-onboarding/PRD.md)); the same for the original of a split file.

**Given** a document of the library
**When** a член правління deletes it, on its page or in the «Документи» list, and confirms
**Then** the document is gone with all its versions and cards, all or nothing, and then its files go to the trash of the association's Google Drive, where they can be restored for 30 days; a failure to move a file there does not bring the document back. It is refused, and the screen names the protocols whose items hold the document (for a source of an earlier value or of an assistant turn, a справа behind a protocol outside чернетка, or a withdrawn protocol it says in general that the document is used), while any version is linked to an item of any protocol, is the source of an earlier decision value or assistant turn, or belongs to a справа that an item of a protocol outside чернетка was started from; a link made at the same moment never ends on a deleted document; a document of another association is answered as if it did not exist, and a person who is not a current член правління is refused as in AC-19

### AC-69 (US-16) — happy path
**Given** the card of the latest version of a PDF with text, a scan or a photo, and reading turned on
**When** a член правління presses «Заповнити з документа»
**Then** the file is sent to Google and the form is filled with what the document says: type, number, date, counterparty, subject, term and the sums; a value that is not in the document leaves its field as it was; «Ваш опис» is never filled; the (i) beside the button says that the file goes to Google. Without the press no file is sent, also after an upload or for a new version

### AC-70 (US-16) — domain invariant
**Given** a form filled by the model
**When** nobody has pressed «Зберегти»
**Then** the card, the library and every protocol text are unchanged; «Зберегти» stores the values as that person's change, and the sums still wait for «Підтвердити» (AC-49). A model never saves or confirms

### AC-71 (US-16) — domain invariant
**Given** a card or form that already has values
**When** a член правління presses «Заповнити з документа»
**Then** a window first asks «Замінити всі» or «Лише порожні» and says that a confirmed sum, if it changes, has to be confirmed again; closing it sends nothing. «Замінити всі» replaces only what the model found; «Лише порожні» changes no filled field. The three amounts are replaced or filled together, never mixed from two sources; an unchanged confirmed sum stays confirmed

### AC-72 (US-16) — happy path
**Given** a value taken from the model
**When** a член правління sees it on the form or later on the saved card
**Then** the field is marked «Заповнила модель» until a person changes the value; what the model proposed and what the person saved are both kept

### AC-73 (US-16) — domain invariant
**Given** a document with several possible totals, a sum in another currency, or digits that cannot be read for certain
**When** the model reads it
**Then** all three sums keep what the form had and the reason is shown beside them; the other fields are filled. Sums are taken as printed: another ПДВ rate, or a ПДВ that differs from the computed one, opens «Ввести вручну» with the printed values, and sums that do not add up are shown with the difference (AC-50), never corrected

### AC-74 (US-16) — error
**Given** no key, an error or a limit of Google, or a document nothing could be read from
**When** a член правління opens the card or asks for a reading
**Then** the button is inactive with the reason on (i), or the screen says what happened and whether to try again, and does not blame the file when Google refused the request itself; the form keeps everything and can be filled by hand. One reading takes at most 60 seconds

### AC-75 (US-16) — domain invariant
**Given** 100 readings by the association in the last 24 hours, or a reading of the same version still running
**When** a член правління asks for one more
**Then** the system refuses, says why, and sends nothing to Google

### AC-76 (US-16) — error
**Given** a reading in progress
**When** the page is closed, or the document is changed, replaced or deleted meanwhile
**Then** after closing, the finished reading is offered on the card without a new request to Google until the card is saved or confirmed; a card saved meanwhile is not overwritten (AC-51); of a replaced version the result is not offered; of a deleted document nothing is kept

### AC-77 (US-16) — authorization
**Given** a person who is not a current член правління, a document of another association, or a document whose text gives orders to the model
**When** a reading is asked for
**Then** the first two are refused as in AC-52 and nothing is sent to Google; the text of a document is only data: the answer passes the checks of a hand-typed card and changes nothing by itself

### AC-78 (US-16) — happy path
**Given** a PDF that holds two or more different documents, for example an invoice and an estimate
**When** the model reads it
**Then** the form stays as it was, and the screen names every document found, with its type, number, sum and pages, and offers «Розділити»; closing changes nothing, the offer stays, and the card can still be filled by hand

### AC-79 (US-16) — domain invariant
**Given** the offer to split
**When** a член правління checks or moves the page borders and presses «Розділити»
**Then** the library gets one document per part, each with its own file of those pages, and the original is deleted with its card, its file going to the trash of Google Drive for 30 days; all or nothing. Every page has to belong to some document, and one page may belong to two. One window then shows all the new documents together (AC-82). A part whose borders were moved, or that the model found but could not read, has an empty card and can be read again

### AC-80 (US-16) — error
**Given** a photo, a document with earlier versions, or a document a protocol rests on
**When** the model finds several documents in it, or a split is asked for
**Then** a photo and a document with earlier versions are not split, and the screen says to upload the documents separately; in a чернетка every item that rested on the original rests on all the new documents; a split is refused, with the reason, while the text of a чернетка holds a value of the original or a protocol outside чернетка uses it

### AC-81 (US-16) — authorization
**Given** a person who is not a current член правління, or a document of another association
**When** a split is asked for
**Then** it is refused as in AC-52 and no file is created

### AC-82 (US-16) — happy path
**Given** the window that opens after a split
**When** a член правління checks the documents and presses «Зберегти картки й підтвердити суми»
**Then** every document is there with its own card, filled by the model and editable, its sums and its own pages; before the press nothing is saved or confirmed. The press saves every card and confirms the sums it shows, by the rules of a hand-typed card (AC-48, AC-50, AC-51). A card without a total, or whose sums do not add up, is saved without a confirmation, an empty card is not saved, and the window says so before the press. A refusal is shown at its document and stops no other; what was typed stays, and the next press does only the rest. Leaving the window loses no document; afterwards each is an ordinary document, and «Назад до протоколу» leads to the protocol the split started from

### AC-84 (US-17) — domain invariant
**Given** a proposal
**When** nobody has taken it
**Then** the texts, cards and protocol are unchanged and the proposal stands beside the person's text. For one question «Замінити мій текст» («Взяти текст» when there is none) puts it into the form and «Зберегти» stores it as that person's wording; «Відхилити» removes the proposal. The name of the item is filled only when it is empty

### AC-85 (US-17) — domain invariant
**Given** a proposed text
**When** it holds a sum, number, date, counterparty or its ЄДРПОУ from a document, the meeting date or the головуючий
**Then** it is a marked value of the card or the meeting, as if a person had inserted it (AC-59–AC-62). A sum may also be computed: cards' sums added or subtracted; spilno computes it from the current cards and shows how. A computed sum counts each document's money once (its net, its VAT or both); another one is replaced by «___» and reported. The report opens with «Доповідач:» and the головуючий, written by spilno; a currency is not printed twice after a sum. A sum from an unconfirmed card, also inside a computed one, is marked «не підтверджено» and blocks the PDF; a text is proposed all the same. A reference to another document, or to a value the card does not have, is replaced by «___» and reported

### AC-86 (US-17) — domain invariant
**Given** a template with the area of the building, the area of all buildings and the document they come from
**When** a text holds the building's share of a cost
**Then** spilno computes base × area / total area and rounds once, half up, to a kopiyka; the percent is printed with two decimals and never used to compute; the calculation is shown. Changing the template later changes no saved text

### AC-87 (US-17) — domain invariant
**Given** a proposed text
**When** a number, sum, date, company name, multiplier, fraction or number symbol, or «без ПДВ» beside a document with ПДВ, stands in it as plain text
**Then** the proposal lists it before it can be taken and says whether it is in the comment, in the sample or in neither; the last two are highlighted, since a number of a sample may be an old one (AC-123). A number directly beside an inserted sum is in neither, whatever the comment or the template say. The search goes by form: a name of a person or a wrong word is not recognised, and the screen says that the text has to be read

### AC-88 (US-17) — happy path
**Given** an item with several documents with different sums
**When** a text is proposed
**Then** the sum follows the comment; without one it is the sum of the document the decision is about (the estimate when an estimate is approved, the invoice when one is paid), else the rule of AC-22. Under the proposal every document of the item is listed with its sum and whether the text uses it

### AC-89 (US-17) — happy path
**Given** an item with several documents
**When** the comment asks for separate decisions, or the documents have nothing in common
**Then** the proposal may hold several questions, up to ten, each with its documents, name and texts; documents of one purchase stay in one question. One press replaces this item with the first question and adds the others after it, each with its documents, all or nothing; after that each is an ordinary item

### AC-90 (US-17) — happy path
**Given** a current член правління
**When** they open «Зразки» in «Налаштування»
**Then** they can add, change and delete samples: a name, the three texts of an item (AC-122), an optional note (who pays, from which money) and, for shared costs, two areas and the document they come from; a note or a text of «Вирішили» is needed. A new one can start empty, from an example (AC-124) or from one of three beginnings: from the fund, from the association's account, a share of a common cost. At most 20; a change over somebody else's is refused; the document of a sample cannot be deleted while the sample names it

### AC-91 (US-17) — happy path
**Given** saved samples
**When** a член правління asks for a text
**Then** they pick one or leave «Підібрати автоматично»; the proposal names the sample it used, or says that none fitted. Without samples the button works too

### AC-92 (US-17) — error
**Given** no key, a refusal, a limit or an outage of Google, more than 10 files or 40 MB, or 100 readings and proposals together in the last 24 hours
**When** a text is asked for
**Then** the button is inactive with the reason on (i), or the screen says what happened and whether to try again; what was typed stays and the item is written by hand as before. An item with neither a document nor a comment has the button inactive with its reason

### AC-93 (US-17) — error
**Given** a proposal being made
**When** the page is closed, or the texts, a card, the documents of the item or the protocol change meanwhile
**Then** after closing, the proposal is offered on the item without a new request until a wording is saved or it is rejected; nothing typed or saved is overwritten; the values shown are those of the current cards; when one of its documents has left the item it is not offered and the screen says why; a second request for the item while one runs is refused; a protocol outside чернетка takes nothing

### AC-94 (US-17) — authorization
**Given** a person who is not a current член правління, an item, template or document of another association, or a file, card, comment or template with orders to the model
**When** a proposal is asked for or taken
**Then** the first two are refused as in AC-67 and nothing is sent to Google; the ревізор sees the texts and templates and has no button; orders are only data: the answer still passes AC-85 and AC-87 and changes nothing by itself

### AC-95 (US-17) — domain invariant
**Given** an item of any чернетка, also one made before
**When** a член правління opens it
**Then** it has «Розгляд», «Запропонував» and «Вирішили», each editable by hand with the same inserted values; an earlier text is in «Вирішили» and the other two are empty. «Перед PDF», «було / стало» and the refusal to remove a used document (AC-61, AC-63–AC-65) cover all three; only an empty «Вирішили» blocks

### AC-96 (US-17) — happy path
**Given** a document card
**When** a person fills it, or a model reads it
**Then** it has «ЄДРПОУ контрагента», optional, exactly eight digits, and a text can show it. Another length is refused, and a ten-digit number with the words that a person's tax number is not entered; a model's value of another form is dropped

### AC-97 (US-17) — happy path
**Given** a proposal for which the documents, the comment and the template did not say something, or which the person wants different
**When** it is shown
**Then** the unknown place is «___» and up to three short questions stand beside the proposal, each with a field, and one field «Що змінити». Answering is optional: the text can be taken as it is. «Оновити пропозицію» makes a new proposal from the earlier one, the answers and the wish, as often as needed, each time as one request of the limit (AC-92). It keeps the template of the earlier proposal, or none when that one used none, unless the person picks another; a share of a deleted template becomes «___» and is reported. When it fails, the earlier proposal and what was typed stay. A fact from an answer counts as given by the person (AC-87). Nothing of it reaches the protocol without AC-84, and there is no chat history on the screen

### AC-100 (US-18) — domain invariant
**Given** saved settings with the first number of the register
**When** protocols are created, voted on and deleted
**Then** a чернетка and a protocol in voting have no number. A number is given when the vote is finished (AC-115): the larger of the first number and the largest number a protocol holds plus one, one running sequence with no year; two finished at the same moment get different ones. Only protocols hold numbers, a voided PDF holds none. The first number cannot be changed while any protocol holds a number

### AC-101 (US-18) — domain invariant
**Given** a protocol готовий до підпису
**When** a член правління enters another number and confirms a warning that the printed copies become void
**Then** it is saved if no other protocol holds it, and the final PDF is made again with it, the old one void; otherwise the system refuses and says the number is taken. In чернетка and during the vote there is no number to change. A (i) says that spilno does not know the numbers of paper protocols

### AC-102 (US-18) — happy path
**Given** a чернетка with no blocking line in «Перед PDF»
**When** a член правління presses «Сформувати PDF і почати голосування»
**Then** spilno makes a preview PDF with the date, form, the association's requisites, agenda, «Розгляд», «Запропонував» and «Вирішили» of every item, blank places for the present, votes and signatures, no number, and on every page «ПРОЄКТ ДЛЯ ГОЛОСУВАННЯ, НЕ ДЛЯ ПІДПИСУ»; it is stored as «Проєкт протоколу від DD.MM.YYYY.pdf» in the protocol's own folder «Протокол від DD.MM.YYYY» on Drive (the folder is not renamed later), shown on the page and can be downloaded; the text closes and voting opens with no votes. Everything printed is kept as it was at that moment: a later change of a card, the requisites, the settings or the board alters neither the PDF nor the kept text. With a blocking line the button is inactive and its (i) says why

### AC-103 (US-18) — domain invariant
**Given** a protocol готовий до голосування or готовий до підпису
**When** a член правління chooses «Повернути до формування» and confirms a warning that the vote resets and the PDFs become void
**Then** it is a чернетка again without a number, the votes are kept as history and no longer counted, and every PDF is marked «недійсний» and stays on Drive. The next preview opens a new vote with no votes. The released number is free (assumption, 2026-12-28). The text is not edited outside чернетка

### AC-104 (US-18) — error
**Given** a PDF being made: the preview, the finished vote, a new number, a new date or a renumbering
**When** Drive is not connected or does not answer, the page is closed, the button is pressed twice, or somebody changes the protocol, a card or a number meanwhile
**Then** there is never a second current PDF, vote or number, and numbers and current PDFs never disagree: either everything of the action is saved or nothing is, the screen says what happened, and pressing again works

### AC-105 (US-18) — domain invariant
**Given** a sum from a card or a computed sum in a text
**When** the template or the comment asks for the sum in words, or a person picks «словами» while inserting it
**Then** the words stand in brackets after the digits, «12 600,00 грн (дванадцять тисяч шістсот гривень 00 копійок)», are written by spilno and not by the model, and follow the card like the digits. Without such a wish only digits are printed

### AC-106 (US-18) — authorization
**Given** the ревізор, the admin who is not on the board, a person who is neither, or a protocol of another association
**When** they make a PDF, vote, finish the vote, change a number or a date, renumber or return a protocol to forming
**Then** the system refuses. The ревізор and the admin see the PDFs, the votes and who gave them; another association's protocols, numbers and PDFs do not exist for the caller, also in the renumbering list

### AC-115 (US-18) — happy path
**Given** a protocol готовий до голосування
**When** a член правління presses «Завершити голосування»; the web warns how many board members lack a vote on an item
**Then** all or nothing: the protocol takes the next number (AC-100), the final PDF is made from the voted content with the number and date and the signature block «Підписи членів правління <name of the association>:» with a line for every board member, the round is closed by the one who pressed, the preview is void and the protocol is готовий до підпису. No «прийнято / не прийнято» is computed. Any current член правління may finish and missing votes do not block (assumption, 2026-12-28)

### AC-116 (US-18) — domain invariant
**Given** a protocol готовий до підпису
**When** a член правління changes the meeting date, an emergency action, and confirms a warning that the printed copies become void and, only where it applies, that the board in force on the new date is not the voted one, that the inserted date will change and that a date typed by hand will not
**Then** the meeting moves to the date with its time of day kept, and the final PDF is made again with the new date in the heading and wherever a voted text inserts the meeting date. The change is never refused because of the board or the texts, the vote stays, and the voted content is never rewritten. The board, the головуючий and the signature lines stay as at the vote, and typed text stays (assumption, 2026-12-28: the board and головуючий stay as voted, and an inserted date follows). During the vote the date does not change; a чернетка changes it as before (assumption, 2026-12-28)

### AC-117 (US-18) — happy path
**Given** protocols готовий до підпису whose numbers do not follow their meeting dates
**When** a член правління presses «Перенумерувати за датами», sees the old and new number of each protocol that changes and accepts
**Then** the new numbers start at the first number of the settings and follow the meeting date, then the time the number was given, then the id; only protocols готовий до підпису change, a signed one keeps its number and the numbering skips it (provisional: the owner's answer «ні, відмови не буде» about renumbering a signed one is an open point of [T29](./tasks/T29-lock-with-signed-copy.md)). Numbers and final PDFs change together and the old PDFs are void (assumption, 2026-12-28: the start and the order). The page advises it with «Номери йдуть не за датами» only when some number is smaller than that of an earlier meeting date (`out_of_order`), not for a gap alone

### AC-118 (US-18) — error
**Given** a list of new numbers on the screen
**When** a protocol, its revision or the computed numbers changed before it is accepted
**Then** nothing changes and the system shows the new list

### AC-119 (US-20) — happy path
**Given** a чернетка
**When** a член правління or the ревізор opens it
**Then** the whole protocol stands beside the texts as pages: header, attendance, agenda, items, vote tables, signatures; on a narrow screen it is the tab «Перегляд». It is the PDF that would go to the vote, with the same words and breaks. It is made anew after each save; unsaved typing is not in it and the screen says so

### AC-120 (US-20) — domain invariant
**Given** a чернетка with an unconfirmed or missing value, «___», or an item without a name or «Вирішили»
**When** its preview is shown
**Then** it is shown all the same, each such place is marked by colour (an empty «Розгляд» or «Запропонував» is left out with its heading, as in the PDF of the vote), and the marks change no word or break. A preview takes no number, writes nothing to Drive or the protocol and starts no vote

### AC-121 (US-20) — happy path
**Given** an offered proposal
**When** the preview is shown
**Then** its texts stand in the protocol in place of the saved ones, marked «пропозиція», several questions as several items; a switch shows the protocol without it. The person's own text changes only as in AC-84

### AC-122 (US-20) — happy path
**Given** a current член правління
**When** they write a sample of an item in «Налаштування»
**Then** it holds the texts of «Розгляд», «Запропонував» and «Вирішили» with named variables such as {сума_рахунка} or {причина}, and is shown inside a whole protocol. A proposal by it keeps its wording; a variable becomes a value of a card, words from the documents or the comment, or «___»

### AC-123 (US-20) — domain invariant
**Given** a sample or a layout that holds a number, sum, date, company or name typed as text
**When** it is saved, used for a proposal or shown in a protocol
**Then** saving lists them and needs a second press; a proposal highlights each one that came from the sample; the preview marks them. None reaches a protocol unnoticed

### AC-124 (US-20) — happy path
**Given** a `.docx`, a PDF with text or pasted text of an earlier protocol
**When** a член правління chooses it as an example
**Then** spilno itself takes out the text, tables included, splits it into the layout and its questions, and replaces the sums, dates, numbers, companies and names it finds by named variables, each listed and changeable back. Nothing has gone to Google and nothing is stored

### AC-125 (US-20) — domain invariant
**Given** the text of an example with its facts replaced
**When** the person presses «Скласти зразки із цього тексту»
**Then** exactly the text they see goes to Google and the answer stands in editable fields. A fact in it that was not in the sent text is reported. Nothing is saved before «Зберегти»; without Gemini or when it fails, the text with the replaced facts can be edited and saved as it is

### AC-126 (US-20) — error
**Given** a file of another kind (an old `.doc` too), a `.docx` over 10 MB or one that unpacks to too much, a PDF or photo over 20 MB, or a text whose parts are not recognised
**When** it is chosen as an example
**Then** the first ones are refused with the reason, a `.doc` with the advice to save it as `.docx` or PDF; for the last the whole text is shown to be divided by hand. No request goes to Google, and links, macros and embedded files in it are never opened

### AC-127 (US-20) — happy path
**Given** a current член правління
**When** they open «Вигляд протоколу» in «Налаштування»
**Then** they can add, change and delete layouts, at most 10, and choose the default; each is one text with the header, headings, order of parts and signatures, with its result beside it. The standard layout is always there and cannot be changed or deleted. A change over somebody else's is refused

### AC-128 (US-20) — domain invariant
**Given** the text of a layout
**When** it is saved without a required part (name of the association, number, date, attendance, agenda, the item's name, «Запропонував», vote table and «Вирішили», signatures), with an unknown variable or with one in a wrong place
**Then** it is refused and every reason is named at once; what was typed stays

### AC-129 (US-20) — happy path
**Given** several layouts
**When** a protocol is being formed
**Then** it uses the default until a член правління picks another for it; when the picked one is deleted it uses the default again, and the deletion says how many protocols that concerns

### AC-130 (US-20) — domain invariant
**Given** a protocol whose vote has started
**When** its layout is changed or deleted, or another default is chosen
**Then** the PDF voted on and the final one keep the layout the vote started with; after a return to forming the current one is used

### AC-131 (US-20) — domain invariant
**Given** templates saved before samples
**When** «Зразки» are opened
**Then** each is there with its name, note, areas and document, without texts, and proposes as before

### AC-132 (US-20) — authorization
**Given** a person who is not a current член правління, or a sample, layout or protocol of another association
**When** a preview, sample or layout is opened or changed
**Then** it is refused as in AC-67; the ревізор sees them and changes nothing and sends nothing to Google

### AC-133 (US-20) — domain invariant
**Given** a scan or a photo of an earlier protocol
**When** a член правління chooses it as an example
**Then** the screen says that the whole file, with names, signatures and sums, will go to Google, and nothing is sent without a separate press each time. The model puts variables in place of the facts; every fact left in its answer is reported before saving

### AC-134 (US-20) — happy path
**Given** an example with several questions
**When** the samples are made from it
**Then** each question of a different structure is a sample of its own and alike ones are one; each can be edited or left out, and one press saves the rest. The original is kept beside them and can be opened, unless the person unticks it. In a protocol several samples can be picked at once, each becoming an item of its own with that sample chosen for its proposal and with empty texts

### AC-135 (US-20) — happy path
**Given** a text of an item, a sample or a layout
**When** a person inserts a table, or a proposal follows a sample that has one
**Then** it is a table with a heading and borders on the screen, in the preview and in the PDF, breaking over pages with its heading repeated. Its sums are values of cards or computed from them, are marked and block the PDF as in the rest of the text, and «|» in a value makes no cell

### Deferred to Stage 2

These keep their ids and text as approved on 2026-10-24, so traceability survives; each is re-validated when Stage 2 is specified (§3).

#### AC-01 (US-01) — happy path  _(Stage 2: effective-dated rules)_
**Given** a член правління and a правило статуту "quorum size" with value 3 in effect since the association was founded
**When** the член правління records a new value 4 taking effect on 2026-12-01
**Then** the system keeps both values with their periods and shows that meetings before 2026-12-01 use 3 and meetings on or after it use 4

#### AC-02b (US-01) — domain invariant  _(Stage 2: effective-dated rules)_
**Given** a член правління changing a правило статуту or a board roster entry
**When** they save the change without a reference to the charter clause or the decision it comes from
**Then** the system rejects it; every saved change is kept with its reference, author and time, and is shown on every protocol that applied it

#### AC-02c (US-01) — happy path  _(Stage 2: quorum computation)_
**Given** a правило статуту "quorum size" recorded as a share of the board, "at least 2/3", in force on the meeting date
**When** the board roster in force on that date has 6 members
**Then** the system computes the meeting quorum as 4 members present, and recomputes it from the roster of each meeting rather than storing a fixed number

#### AC-03b (US-02) — authorization  _(dropped 2026-10-25: any current член правління edits, AC-29)_
**Given** a board meeting whose record names its головуючий, and a protocol draft for it
**When** another член правління tries to change a slot or the text of that draft
**Then** the system refuses and names the головуючий; any current член правління may change who presides over the meeting, and that change is recorded with its author and time

#### AC-05 (US-03) — happy path  _(Stage 2: quorum and majority)_
**Given** a board of 5 members, a quorum rule of 3 and a majority rule "more than half of the members present who may vote on the item" in force on the meeting date, 4 members marked present, and the item's wording frozen as готовий до голосування
**When** 3 members cast "for" and 1 casts "against"
**Then** the system shows the meeting quorum as reached and the item as passed, with the counts and the rule versions it applied

#### AC-05b (US-03) — domain invariant  _(Stage 2: quorum and majority)_
**Given** 4 members present who may vote on an item and the majority rule from AC-05
**When** 2 members cast "for" and 2 abstain
**Then** the system shows the item as lacking a majority (an abstaining member counts as present, not as "for"), raises a попередження, and still allows marking the draft готовий до підпису, with the item printed as not adopted or removed by the головуючий

#### AC-05c (US-03) — error  _(Stage 2: blocking checks)_
**Given** a quorum rule of 3 in force on the meeting date and 2 members marked present
**When** the головуючий checks the draft before marking it готовий до підпису
**Then** the system shows a блокуюча перевірка "no meeting quorum" naming the rule and its charter clause, passable only with an обхід блокування (AC-12)

#### AC-06 (US-03) — domain invariant  _(Stage 2: quorum and majority)_
**Given** 3 of 5 members present, a quorum rule of 3, and the rule "a non-voting member does not count toward an item's quorum" in force
**When** the головуючий records a неучасть у голосуванні for one member on one item
**Then** the system shows the meeting quorum as reached and that item as lacking quorum, names the rule that excluded the member, and raises a попередження for the item rather than a блокуюча перевірка

#### AC-07 (US-03) — error  _(Stage 2: attendance and non-voting rules)_
**Given** a головуючий recording votes on an item
**When** they mark a member as not voting without choosing a reason
**Then** the system does not accept it and asks for one of: left or joined during the meeting, personal interest, another legal restriction

#### AC-08 (US-03) — domain invariant  _(Stage 2: attendance and non-voting rules)_
**Given** a person whose board term ended before the meeting date
**When** the головуючий tries to mark that person present
**Then** the system refuses and explains that only members whose term covers the meeting date can attend and vote

#### AC-10 (US-04) — domain invariant  _(Stage 2: source of truth as a blocking rule)_
**Given** a decision whose amount slot has a value but no confirmed source document
**When** the головуючий checks the draft before marking it готовий до підпису
**Then** the system shows a блокуюча перевірка "number without a confirmed source" pointing at that slot

#### AC-11 (US-05) — domain invariant  _(Stage 2: blocking checks)_
**Given** a правило статуту "board competence limit 150,000 UAH" in force on the meeting date
**When** a decision's confirmed amount is 184,500 UAH
**Then** the system shows a блокуюча перевірка naming the rule and its charter clause, and does not allow marking the draft готовий до підпису without an обхід блокування

#### AC-12 (US-05) — happy path  _(Stage 2: overrides)_
**Given** a draft with one блокуюча перевірка
**When** a член правління records an обхід блокування with the reason "emergency roof repair; general meeting to ratify"
**Then** the system allows marking the draft готовий до підпису and keeps the override with its reason, author and time next to the protocol in the реєстр протоколів

#### AC-12b (US-05) — domain invariant  _(Stage 2: overrides)_
**Given** an обхід блокування recorded for "board competence limit" on an amount of 184,500 UAH
**When** the amount is later changed to 300,000 UAH, or another блокуюча перевірка appears
**Then** the override no longer applies: it covers only the one check and the values it was recorded for, a new override with its own reason is needed, and the old one stays in the draft's history

#### AC-13 (US-05) — error  _(Stage 2: overrides)_
**Given** a draft with a блокуюча перевірка
**When** a член правління attempts an обхід блокування with an empty reason
**Then** the system refuses and explains that an override needs a written reason

#### AC-14d (US-06) — domain invariant  _(Stage 2: reading the signed scan)_
**Given** a signed scan being uploaded for a draft marked готовий до підпису
**When** the protocol number or meeting date the system reads from the scan differs from the draft's, or cannot be read
**Then** the system shows a попередження with both values side by side and still lets the член правління lock the protocol: an uploaded signed scan counts as the adopted protocol

#### AC-17b (US-06) — domain invariant  _(Stage 2: rule and document snapshots)_
**Given** a locked protocol
**When** a правило статуту or a roster term is later recorded with an effective date before its meeting, or a case document it cites is changed or replaced
**Then** the protocol keeps the rule versions, roster, computed quorum and majority, and the document versions its slots were confirmed against, and the реєстр протоколів and the export show those; the back-dated entry affects only drafts

#### AC-17c (US-06) — domain invariant  _(Stage 2: revoking a чинне рішення)_
**Given** a new decision that references a чинне рішення in the реєстр протоколів
**When** the головуючий marks the reference as "revokes", "replaces" or "only refers to", and the new protocol is locked
**Then** a revoked or replaced decision is shown in the реєстр протоколів as no longer чинне, with a link to the decision that ended it; a decision that is only referred to stays чинне

#### AC-20 (US-08) — happy path  _(Stage 2: export)_
**Given** a locked protocol
**When** a член правління exports it
**Then** the system produces one downloadable file with the signed scan, a decision summary with votes and quorum, and every cited case document in the version the protocol cites

#### AC-23 (US-10) — domain invariant  _(Stage 2)_
**Given** an agenda-item type with a шаблон формулювання
**When** the головуючий tries to edit the fixed text of that item
**Then** the system refuses, names the template and its source, and lets them fill only the template's slots

#### AC-23b (US-10) — domain invariant  _(Stage 2)_
**Given** a locked protocol whose agenda item used a шаблон формулювання
**When** a член правління records a new version of that template taking effect on a later date
**Then** the locked protocol keeps its original wording, and only drafts for meetings on or after that date use the new version

#### AC-24 (US-11) — happy path  _(Stage 2)_
**Given** an agenda item approving a contract with a counterparty
**When** the головуючий records the votes
**Then** the system shows a попередження reminding them to record неучасть у голосуванні for any member with personal interest, linked to the charter or law clause, and does not stop the draft from being marked готовий до підпису

#### AC-25 (US-11) — cross-context  _(Stage 2)_
**Given** a decision spending from a джерело коштів for which the association's financial records already hold other contracts approved by decisions that are still чинні (AC-17c)
**When** the головуючий drafts the decision
**Then** the system shows those decisions and contracts alongside as a попередження with links to them, and does not stop the draft from being marked готовий до підпису

#### AC-25b (US-11) — domain invariant  _(Stage 2)_
**Given** a чинне рішення in the реєстр протоколів on the same counterparty, or on the same subject — for now the same agenda-item type (matching rule, §8)
**When** the головуючий drafts a new decision
**Then** the system shows the earlier decision alongside as a попередження with a link to it, and does not stop the draft from being marked готовий до підпису

#### AC-27 (US-12) — domain invariant  _(Stage 2: source of truth as a blocking rule)_
**Given** the головуючий writes that the estimate will come later instead of attaching it
**When** the system proposes the draft
**Then** the amount slot is marked as resting on a note, not a document, and stays a блокуюча перевірка "number without a confirmed source" until a document is attached and the slot confirmed

## 6. Non-functional requirements

| Aspect | Target | Measurement |
|---|---|---|
| Latency p95 — read: open a draft or a registry decision, registry search | ≤ 200 ms | request-duration metric in the service telemetry |
| Latency p95 — write without a file | ≤ 500 ms | request-duration metric in the service telemetry |
| Signed-copy and case-document upload | files up to 20 MB, PDF / JPEG / PNG; p95 ≤ 3 s for 20 MB | upload-duration metric; rejected-size count |
| Protocol PDF, from the press to the open vote | p95 ≤ 5 s | request-duration metric |
| Reading a document by a model | at most 60 s, then an error; p95 ≤ 20 s | duration of readings, stored with each |
| Proposing the texts of an item | at most 60 s, then an error; p95 ≤ 30 s | duration of proposals, stored with each |
| Integrity of locked protocols | 0 changes to text, meeting facts or signed copy after lock | periodic fingerprint comparison of every locked protocol, alert on mismatch |
| Durability of the registry | RPO ≤ 24 h (nightly backup), RTO ≤ 4 h; restore verified quarterly | nightly backup log + quarterly restore drill record |
| Retention | locked and withdrawn protocols, print copies and scans kept ≥ 5 years, never hard-deleted | storage policy |
| Availability | 99.5 % monthly | uptime check, monthly window |

## 6.1 Security / privacy

- **Data classification:** confidential — signed legal records of the association plus personal data of co-owners, board members and contractors.
- **Personal data touched:** board members' names and terms (internal); names, apartment numbers and payment details of co-owners and sole-proprietor contractors inside case documents (confidential); handwritten signatures on signed copies, handwritten-correction notes and conversation requests that may name people (confidential).
- **AuthZ/AuthN impact:** new capability boundary — only current члени правління (term covers today) can see cases, drafts and the реєстр протоколів; access ends on the term end date; any current член правління edits a draft (AC-29), starts or ends a poll, prints, uploads a signed scan with the meeting facts, withdraws a draft, and keeps the roster and settings, and the author of each is recorded; each member casts only their own попереднє голосування (AC-05e). One association in Stage 1. The app has no sign-in yet: identifying a член правління is a prerequisite (§8).
- **Abuse cases:**
  - Former member access: a person whose term ended opens the registry → access denied, existence of records hidden (AC-19).
  - Rewriting history: someone edits a locked protocol to cover a decision → refused; corrections only through a new referencing decision; integrity check alerts on any mismatch (AC-17, §6).
  - The poll passed off as the meeting's vote: a poll tally is presented as an absentee board decision → the poll is labelled informal everywhere, never printed and never pre-fills the meeting facts (AC-41).
  - Wrong signed copy: a scan of a different protocol is uploaded → the scan, the meeting facts, the uploader and the time are kept for audit (AC-14); reading the scan is Stage 2 (AC-14d).
  - Instructions hidden in a document: a case document contains text meant to steer the proposed protocol → the system only proposes; every number stays unconfirmed until a person confirms it, and generated text holds no fact outside the slots (AC-21, AC-28). The same holds for a card filled by a model: a person saves it and confirms the sum (AC-70, AC-77). A proposed text puts sums only through references to cards, reports every other number, and waits for a person's press (AC-84, AC-85, AC-87, AC-94).
  - Malicious upload: an uploaded file carries active content → only document and image formats are accepted by content, files are served for download, and the preview shows them only as a PDF or an image, never as a page (AC-54).
- **Security review:** Required — new authorization boundary and new personal data.

## 7. Metrics / KPIs

- **Post-signature corrections and re-votes** — baseline: TBD (count across the 30+ existing protocols, §8), target: 0 per year within 12 months of release.
- **Confirmed proposed numbers** — baseline: ~0% (no protocol links numbers to sources today), target: 100% of the numbers the system proposed in locked protocols confirmed or corrected by a person, each with a link to its case document, from the first locked protocol.
- **Time to find a past decision with its basis** — baseline: often impossible after ~6 months, target: ≤ 1 minute for any locked protocol within 3 months of release.
- **Time per protocol** — baseline: TBD (time the next 2-3 protocols by hand, §8), target: ≤ half the baseline within 3 months of Stage 1.
- **Adoption** — baseline: 0%, target: ≥ 80% of the association's board protocols locked in the system within 3 months of release.
- **Override rate** (Stage 2) — baseline: 0 (new), target: ≤ 10% of locked protocols carry an обхід блокування, reviewed quarterly.

## 8. Open questions

- [ ] Does the OSBB law or the charter restrict a member's vote on personal interest, and does a non-voting member count toward that item's quorum? Default now: not counted, as a правило статуту; checks are Stage 2. — owner: Andrii Opryshko, due: before Stage 2
- [ ] Which meeting forms does the charter allow for the board, and who signs the protocol? Default now: recorded in the association settings before the first protocol and printed on every copy (AC-42). — owner: Andrii Opryshko, due: before Stage 1 release
- [ ] How many of the 30+ protocols needed post-signature correction or a re-vote (KPI baseline)? — owner: Andrii Opryshko, due: 2026-11-04
- [ ] What is the time per protocol today (time the next 2-3)? — owner: Andrii Opryshko, due: 2026-11-30
- [ ] How does a член правління sign in, given the app has no sign-in yet? Default now: decided in architecture as a prerequisite. — owner: Andrii Opryshko, due: before /sdlc-architecture-design
- [ ] Which agenda-item types need a шаблон формулювання, and who reviews the templates? Default now: none until reviewed. — owner: Andrii Opryshko, due: before Stage 2
- [ ] Where do general-meeting чинні рішення come from for related-decision warnings? Default now: only board decisions in the реєстр протоколів. — owner: Andrii Opryshko, due: before Stage 2
- [ ] Do the financial records hold each contract's джерело коштів and a link to the decision that approved it (needed by AC-25)? Default now: in Stage 1 the джерело коштів is a slot the system proposes and a person confirms, linked to its document; the finance fields come with Stage 2. — owner: Andrii Opryshko, due: before Stage 2
- [ ] May case documents and conversation requests with personal data be processed by a text-generation service outside the association's own hosting? Default now: only with an agreement that excludes training on the data. — owner: Andrii Opryshko, due: before /sdlc-architecture-design
- [ ] How is "the same subject" matched for related-decision warnings (AC-25b): agenda-item type, keywords, or meaning? Default now: the same agenda-item type. — owner: Andrii Opryshko, due: before Stage 2
- [ ] Must the correction note of a signed protocol sit beside each corrected agenda item (AC-15), which needs one note per item instead of one per protocol? Default now: one note per protocol, shown as its own section of the signed view (T43). — owner: Andrii Opryshko, due: before Stage 2
