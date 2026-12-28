---
status: Proposed
owner: "Andrii Opryshko"
reviewers: []
updated_at: "2026-12-28"
feature_size: L
stage: "04-05"
ticket: ""
---

# 0026 — Correct the signed copy by a new snapshot, and keep the paper's number apart from the current one

- **Status:** Proposed
- **Date:** 2026-12-28
- **Deciders:** Andrii Opryshko (product owner), with Claude
- **Amends:** [ADR-0007](./0007-lock-protocols-as-fingerprinted-immutable-snapshots.md) (one snapshot per protocol; the job), [ADR-0018](./0018-enter-meeting-facts-with-the-signed-scan-and-refuse-lock-without-them.md) (a typo is frozen; where the facts are kept), [ADR-0024](./0024-make-the-protocol-pdf-in-the-request-and-open-the-vote-with-it.md) (renumbering skips signed protocols)

## Context

The signed scan and the meeting facts lock a protocol. As planned, nothing about it could change afterwards. On
2026-12-28 the product owner decided two things that this plan does not allow:

1. A wrong scan or a wrong count can be corrected, with a reason; what was there before stays visible.
2. «Перенумерувати за датами» also renumbers signed protocols, after a warning. The paper keeps its old number, and
   spilno shows both.

The snapshot row is append-only and its fingerprint covers the number, so neither can be an update of that row.

## Decision drivers

- The text, the final PDF and every scan ever uploaded stay provable (QG-1).
- The register can be put in date order whatever is signed already.
- No second place that holds the same fact.
- There is no worker (ADR-0024).

## Considered options

1. **A chain of snapshots; the current number only in `protocols.number`.**
2. **Unlock**: the protocol goes back to готовий до підпису and is locked again. From there it can also be returned to
   forming, which would let a signed text be changed.
3. **Mutable tables beside the snapshot** for facts and number. The facts would no longer be fingerprinted.

## Decision outcome

**Chosen:** Option 1.

- **Correction.** A new row of `protocol_snapshots` with `replaces_snapshot_id` pointing at the one it replaces. It copies
  the text, requisites, PDF, paper number and date, and holds the new scan or the earlier one, the facts and the reason.
  The current snapshot is the one nothing replaces. Two unique indexes allow one first snapshot per
  protocol and one replacement per snapshot, so two people cannot correct the same version. The protocol stays
  підписаний. The append-only triggers stay as they are.
- **Number.** `protocol_snapshots.number` and `registry_entries.number` are the number **on the paper** and never change.
  `protocols.number` is the current one; every read of the реєстр takes it from there. Renumbering changes a signed
  protocol by that one column and its revision, with no new PDF and no Drive call for it.
- **Date.** The date of a signed protocol does not change: it is on the paper, and the owner asked for the number only
  (assumption, 2026-12-28).
- **Facts live in the snapshot only.** `meeting_facts`, `meeting_attendees` and `meeting_item_votes` stay empty: the
  реєстр reads the snapshot, and a second copy could disagree with it. The tables are not dropped here.
- **Text as printed.** The snapshot holds the pieces of `poll_rounds.frozen` with the final number and date, not слоти.
  `getSignedProtocol` returns plain text per item. `schema_version` stays 1: the app has never written a snapshot.
- **Locking uses the engine of ADR-0024:** check in a short transaction → upload the scan outside any transaction → one
  transaction that takes the locks in the same order, checks again and writes everything → remove the uploaded file on
  an error. Once the scan has been received, it finishes even if the page is closed.
- **Read-only on Drive in the request, after the commit,** for the final PDF, the scan and the cited documents. A
  failure is logged by id and code and does not undo the lock. It is not retried; T32 will look for files that are not
  read-only. spilno finds a changed file by its sha256 in any case.

- **Check of the scan** (added by the product owner on 2026-12-28, AC-142–AC-144). The reader of
  [ADR-0021](./0021-read-a-document-in-the-request-and-save-only-what-a-person-accepts.md) with its key, model, time limit and
  error codes gets the file before it is stored and returns only what is printed: number, date, code, item names, the
  draft mark, whether there are signatures. The expected values are not sent to it, so it cannot simply agree with them.
  Go compares; item names by their words, since a scan is read with mistakes. The check starts when the file is chosen,
  which the form says, and is a separate request, so a slow model does not hold the lock. It never refuses: a
  wrong reading must not stop a right scan. Only the fact of the request is stored (`signed_copy_checks`), for the shared
  limit of 100 requests in 24 hours.

## Consequences

**Positive**
- A mistake is repaired in a minute, and the history shows who did it, when and why.
- Renumbering a signed protocol costs no file and no signature.

**Negative**
- A signed protocol can have a different number in spilno and on paper. Both are shown wherever they differ.
- The whole signed scan, with names and signatures, goes to Google when a key is set.
- The scan travels twice: for the check and for the lock.
- One protocol's current number can be another one's paper number. The label «на папері № …» tells them apart.
- Readers of snapshots must take the current one of the chain.
- Rolling back the migration that drops `UNIQUE (protocol_id)` fails once a correction exists.

## Links

- PRD: [PRD.md](../PRD.md) AC-14, AC-15, AC-16, AC-17, AC-34, AC-40, AC-117, AC-136–AC-144
- Task: [T29](../tasks/T29-lock-with-signed-copy.md)
