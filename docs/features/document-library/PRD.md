---
status: Draft
skill: ao-prd
retrospective: true
sources: ["PR #95", "PR #97", "PR #100", "PR #105", "PR #106", "PR #112", "board-protocol PRD US-14", "board-protocol ADR-0019"]
owner: "Andrii Opryshko"
reviewers: []
updated_at: "2026-12-28"
feature_size: "M"
stage: "03"
depth: "easy"
ticket: ""
---

# PRD — document-library

> Written after the feature shipped, from PR #95, its code and [board-protocol PRD](../board-protocol/PRD.md) US-14.

> **Inputs:** [idea brief](./idea-brief.md) · [CONTEXT](./CONTEXT.md)
> **Reference context:** `services/core/internal/governance` (`app/documents.go`, `domain/document_card.go`)
> **Other channels:** [ADR-0019](../board-protocol/adr/0019-start-from-the-protocol-and-keep-documents-in-an-association-library.md), [T45](../board-protocol/tasks/T45-document-library-and-card.md)

## 1. Context

A член правління came to make a protocol, but first had to create a справа and fill it with files. One кошторис or
рахунок also serves several protocols, while a справа tied it to one bundle. The product owner met this on 2026-12-27,
before the first release.

Documents therefore belong to the association and live in one library, «Документи». Each document has versions, and each
version has a картка that a person fills in beside the file. Sums are confirmed by a person; nothing here is written by
AI, and spilno only computes ПДВ and checks the addition.

The running record stays in the parent: **board-protocol PRD US-14 (AC-45..AC-54, AC-68) is the source of truth**; this
document restates the state on main for this feature alone. Changes made after PR #95:
- PR #97: one sum with «У сумі є ПДВ 20%» and one «Підтвердити» (PR #95 confirmed each sum by its own button); deletion of a document; a справа upload no longer accepts a replaced version.
- PR #100: the ревізор and the адміністратор off the board only read. PR #105: «ЄДРПОУ контрагента» on the card.
- PR #106: the fund can hold a document. PR #112: the history of changes keeps the cards of a deleted document.

## 2. Goals

- A document is uploaded once and any protocol can rest on it.
- Only sums that a person checked count as confirmed, and it is known who confirmed them and when.
- Documents already kept in справи appear in the library with nothing copied or lost.

## 3. Non-goals

- Reading a document or splitting a file by a model — a separate step, [document-reading](../document-reading/PRD.md).
- Linking documents to agenda items and showing «У протоколах» — [protocol-page](../protocol-page/PRD.md).
- Several files in one upload, currencies other than the гривня — left out in T45.
- Attaching a file already on the association's Drive — spilno sees only files it created (ADR-0005).

## 4. User stories

### US-01: Keep a document once
**As a** член правління **I want** to upload a кошторис, рахунок, договір or акт once **So that** any protocol can rest on it

### US-02: Fill in the card beside the file
**As a** член правління **I want** to fill in the картка while I see the document **So that** I do not switch between programs

### US-03: Confirm the sums
**As a** член правління **I want** to confirm the sums I checked **So that** only checked sums are trusted

### US-04: Find a document
**As a** член правління or ревізор **I want** to search and filter the library **So that** I find a document and what is still unconfirmed

### US-05: Replace a document with a new version
**As a** член правління **I want** to upload a new version **So that** the earlier file and its картка stay as they were

### US-06: Delete a document uploaded by mistake
**As a** член правління **I want** to delete a document nothing rests on **So that** the library holds only real documents

## 5. Acceptance criteria

«Parent» names the board-protocol criterion with the same behaviour.

### AC-01 (US-01) — happy path
Parent: AC-45.
**Given** a current член правління of an association with connected storage
**When** they upload a PDF, JPEG or PNG in «Документи»
**Then** the document belongs to the association and to no справа, is first in the library, and its page opens with an empty картка at «Заповніть картку»

### AC-02 (US-01) — error
Parent: AC-45.
**Given** a file that is empty, over 20 MB, not a PDF, JPEG or PNG by its content, or with an unusable name
**When** a член правління uploads it
**Then** it is refused with the reason and nothing is stored

### AC-03 (US-01) — error
Parent: AC-45, [association-onboarding](../association-onboarding/PRD.md) AC-28.
**Given** an association whose storage is not connected or does not answer
**When** a член правління uploads a document
**Then** the system says which of the two it is and no document appears

### AC-04 (US-01) — happy path
Parent: AC-46.
**Given** documents uploaded into справи before the library existed
**When** a член правління opens «Документи»
**Then** the latest version of each is listed, opens with an empty картка and its earlier versions, and the справа still shows it; where versions had branched, the end of each branch is listed

### AC-05 (US-05) — happy path
Parent: AC-47.
**Given** a document with a filled картка
**When** a член правління uploads a new version
**Then** the library lists only the new version; its картка starts with the type, number, counterparty, its ЄДРПОУ, subject, term and description of the earlier one, with no date, sums or confirmations; the earlier version opens from it unchanged and read-only

### AC-06 (US-05) — domain invariant
Parent: AC-47.
**Given** a version that is already replaced, or two people who replace the same version at once
**When** somebody replaces it or changes its картка
**Then** the system refuses; of two simultaneous new versions exactly one is kept and the other file is removed from the storage

### AC-07 (US-02) — traceability
Parent: AC-48.
**Given** the картка of the latest version
**When** a член правління saves any of its fields, some of them empty
**Then** the values are kept as a new revision with its author and time, and earlier revisions stay as they were

### AC-08 (US-02) — error
Parent: AC-48, AC-96.
**Given** a картка with a too long text, a negative or too large sum, or an ЄДРПОУ that is not eight digits
**When** a член правління saves it
**Then** nothing is saved, every broken field is named at once, and what was typed stays; a ten-digit number is answered as a personal tax number that is not entered, without repeating it

### AC-09 (US-03) — happy path
Parent: AC-49.
**Given** the картка of a document
**When** a член правління types «Сума до сплати» and ticks «У сумі є ПДВ 20%»
**Then** «ПДВ» is a sixth of the sum rounded to the kopiyka, half up, and «Без ПДВ» is the rest, both shown before saving; unticked, only «Сума до сплати» is stored; «Ввести вручну» opens the three sums, as does a stored картка that fits neither case

### AC-10 (US-03) — traceability
Parent: AC-49.
**Given** a saved картка with sums that add up
**When** a член правління presses «Підтвердити»
**Then** every present sum is confirmed at once, with who and when; a later change of one sum drops only its confirmation; without sums, or with unsaved edits, the button is off and says why

### AC-11 (US-03) — domain invariant
Parent: AC-50.
**Given** a картка
**When** its sums are saved or confirmed
**Then** it is «Підтверджено» only with every present sum confirmed and, with all three present, «Без ПДВ» + «ПДВ» equal to «Сума до сплати» to the kopiyka; otherwise «Перевірте суми» with the difference shown; a saved картка without sums is «Без сум»

### AC-12 (US-02) — error
Parent: AC-51.
**Given** two члени правління with one картка open
**When** the second saves or confirms after the first
**Then** the system refuses, keeps the first change, and what the second typed stays on the screen until they load the current картка

### AC-13 (US-01) — authorization
Parent: AC-52.
**Given** a person who is not on the board of the association, or a document of another association
**When** they list, open, upload, save, confirm, delete or download
**Then** the person is refused, and a document of another association is answered exactly like one that does not exist

### AC-14 (US-04) — authorization
Parent: AC-52; [repo ADR 0007](../../adr/0007-one-association-per-installation-by-default.md).
**Given** a ревізор, or the адміністратор off the board
**When** they open «Документи»
**Then** they read the library and the cards and see no upload, save, confirm or delete; a change they send anyway is refused; in a вимкнене ОСББ the library is refused to everybody

### AC-15 (US-04) — happy path
Parent: AC-53.
**Given** a library with documents of several types
**When** a person searches by part of a file name, number or counterparty, picks a type, or ticks «Лише непідтверджені»
**Then** only matching documents are listed, newest first, page by page, whatever the letter case and also for names a Mac stores decomposed; «Лише непідтверджені» lists «Заповніть картку» and «Перевірте суми»; an empty result says so

### AC-16 (US-02) — happy path
Parent: AC-54.
**Given** the картка of a PDF, JPEG or PNG on a wide screen
**When** a person opens it
**Then** the file is shown beside the fields and stays in view while they scroll; when it cannot be shown, the screen says so, and the картка and a download link stay usable

### AC-17 (US-06) — happy path
Parent: AC-68.
**Given** a document nothing rests on
**When** a член правління deletes it, on its page or in the list, and confirms
**Then** all its versions and cards are gone, all or nothing, and then its files go to the trash of the association's Drive; a failure there does not bring the document back; the history of changes keeps the file name and card changes for 3 years

### AC-18 (US-06) — domain invariant
Parent: AC-68, AC-90.
**Given** a document any version of which is linked to an agenda item, is the source of an earlier decision value or assistant turn, is the basis of a шаблон рішення, or belongs to a справа behind a protocol outside чернетка
**When** a член правління deletes it
**Then** the system refuses and nothing is removed; a link made at the same moment never ends on a deleted document

### AC-19 (US-06) — cross-context
Parent: [association-onboarding](../association-onboarding/PRD.md) AC-39.
**Given** a document that the фонд of the association holds
**When** a член правління deletes any version of it
**Then** the system refuses until the document is taken off the фонд

### AC-20 (US-01) — domain invariant
Parent: none; described in PR #95.
**Given** an uploaded file whose record may or may not have been written, because the answer of the database was lost
**When** spilno cleans up after the failed upload
**Then** the file stays in the storage and only its storage id is logged; after a definite failure the file is removed

**Legal competence:** N/A - the library takes no decision (brief §18).

## 5.1 Error catalogue

Texts are those of `apps/web/src/i18n/uk.ts`, shortened where marked «…».

| Code | Kind | Message to the actor | AC |
|---|---|---|---|
| `governance.file_invalid` | validation | Файл має бути PDF, JPEG або PNG і не більший за 20 МБ. | AC-02 |
| `governance.drive_not_connected` | conflict | the shared notice about the storage that is not connected | AC-03 |
| `governance.storage_unavailable` | unavailable | Сховище файлів зараз не відповідає. Спробуйте трохи згодом. | AC-03 |
| `governance.document_superseded` | conflict | Цю версію вже замінено новішою, тому зміни не прийнято. | AC-06 |
| `governance.document_card_conflict` | conflict | Картку щойно змінили. Ваш текст лишився на екрані. … | AC-12 |
| `governance.document_in_use` | conflict | Документ використовує протокол, раніше записане рішення, шаблон рішень … | AC-18, AC-19 |
| `identity.session_required` | authorization | the sign-in page opens | AC-13 |
| `identity.not_current_member` | authorization | the «no access» page opens | AC-13 |
| `identity.board_only` | authorization | the shared text that only the board may change this | AC-14 |
| `identity.association_disabled` | authorization | the shared notice of a вимкнене ОСББ | AC-14 |

A missing document, a broken field of the картка (AC-08), an unknown previous version and an empty sum to confirm carry no code.

## 6. Non-functional requirements

| Aspect | Target | Measurement |
|---|---|---|
| File size | ≤ 20 MB (`domain/case.go`, `MaxDocumentSize`); request body ≤ 21 MiB (`governance/module.go`) | `TestLibraryUpload` |
| Upload latency | p95 ≤ 3 s for 20 MB (parent PRD §6) | not measured for the library |
| List and search latency | TBD: the parent's ≤ 200 ms names drafts and the registry, not the library | not measured |
| Page size | 20 by default, at most 100 (`app/meetings.go`) | `TestListDocumentsSearchAndPages` |
| Clean-up of the storage after a write | ≤ 30 s (`app/cases.go`, `storageCleanupTimeout`) | constant |
| Integrity of sums | integer kopiyky, at most 99 999 999 999 999 (`domain/document_card.go`) | `TestDocumentCardLimits` |

## 6.1 Security / privacy

- **Data classification:** confidential: documents of the association may name people and hold payment details.
- **Personal data touched:** file names, counterparty (may be a sole proprietor), subject, description, file contents.
- **Authorization impact:** the board writes; the ревізор and the адміністратор off the board read (AC-14).
- **Abuse cases:**
  - Reading another association's document: answered like a missing one (AC-13).
  - A file with active content: types are checked by content, files are served only as attachments, the preview is a PDF or image from a `blob:` URL (ADR-0019).
  - A personal tax number typed as ЄДРПОУ: refused and not repeated (AC-08).
  - Personal data in logs: only ids and error codes are logged (`TestLibraryLogsNoPersonalData`).
- **Security review:** PR #95 lists `/security-review` and a tenant-isolation review as done, no blocker, high or medium left.

## 7. Metrics / KPIs

N/A - not recorded at the time: no baseline or target was set for the library, and no number is invented here.

## 8. Open questions

- [ ] What is the latency target for the library list? The search scans the association's documents without a text index. Default now: none. — owner: Andrii Opryshko, due: TBD
- [ ] The parent AC-68 does not name two reasons for a refused deletion that the code has: the basis of a шаблон рішення (parent AC-90) and the фонд (association-onboarding AC-39). Default now: the code is right, the list is incomplete. — owner: Andrii Opryshko, due: TBD
- [ ] The parent SAD Flow 8 says a background job `remove_orphan_file` removes the file of a failed write; the code removes it in the request, best effort, and logs a failure. Default now: the code stands. — owner: Andrii Opryshko, due: TBD
- [ ] The server confirms sums that do not add up (the state stays «Перевірте суми»); only the screen refuses the press. Is that intended? Default now: yes, `TestConfirmDocumentAmounts` fixes it. — owner: Andrii Opryshko, due: TBD
- [ ] PR #95 deferred `REVOKE DELETE` on card revisions. Deleting a document (PR #97) needs that right, so the deferral looks obsolete. — owner: Andrii Opryshko, due: TBD
- [ ] Deferred in PR #95, state on main not checked here: a stored file name may carry an extension that does not match its content; after an upload the preview reads the file back from Drive. — owner: Andrii Opryshko, due: TBD

## 9. Migration plan

- New record: the картка revision of a document version. Documents of existing справи are listed as they are; no row is copied or changed.
- Rollback: refused while a document without a справа exists. PR #95 says to take a dump first, because after the first library upload going back means restoring it.
- Rollout: one release; the API applies the migrations on start. Details: [data-model.md](./data-model.md).

## 10. RBAC and state machine

### Roles and actions

| Role | List, open, download | Upload, new version | Save, confirm | Delete |
|---|---|---|---|---|
| член правління | ✓ | ✓ | ✓ | ✓ |
| ревізор | read only | ✗ | ✗ | ✗ |
| адміністратор off the board | read only | ✗ | ✗ | ✗ |
| anybody else | ✗ | ✗ | ✗ | ✗ |

### States

State of the sums of the latest картка (стан сум):
- **Заповніть картку** — no person has saved the картка of this version.
- **Без сум** — saved without sums.
- **Перевірте суми** — a sum is unconfirmed, or the three do not add up.
- **Підтверджено** — every present sum is confirmed and the three, if present, add up.

### Allowed transitions

| From → To | Who | Condition | AC |
|---|---|---|---|
| Заповніть картку → Без сум | член правління | saved without sums | AC-11 |
| Заповніть картку, Без сум → Перевірте суми | член правління | saved with sums | AC-11 |
| Перевірте суми → Підтверджено | член правління | sums confirmed and adding up | AC-10, AC-11 |
| Підтверджено → Перевірте суми | член правління | a sum changed | AC-10 |
| any → Без сум | член правління | sums removed and saved | AC-11 |

### Refused transitions

| From → To | Why refused | AC |
|---|---|---|
| any change of a замінена версія | a document has one line of versions | AC-06 |
| any change from a stale картка | the first change is kept | AC-12 |
| a document in use → deleted | something rests on it | AC-18, AC-19 |
