---
status: Accepted
owner: "Andrii Opryshko"
reviewers: []
updated_at: "2026-12-27"
feature_size: L
stage: "04-05"
ticket: ""
---

# 0021 — Read a document in the request and save only what a person accepts

- **Status:** Accepted
- **Date:** 2026-12-27
- **Deciders:** Andrii Opryshko (product owner), with Claude
- **Amends:** [ADR-0004](./0004-use-gemini-api-for-document-reading-and-drafting.md) (port, transport, what is sent and when), [ADR-0006](./0006-run-background-work-in-worker-via-river-queue.md) (reading is not a job)

## Context

Task C lets Gemini fill the card of a document. A decision text reads the current card live ([ADR-0020](./0020-bind-values-in-the-decision-text-to-document-cards.md)),
and the number, date and counterparty have no confirmation, so a wrong value written by a model straight into the card
could reach a PDF unnoticed. The file may hold personal data and goes to Google.

Product owner, 2026-12-27: a file goes to Google only after a button is pressed; values reach the card only with
«Зберегти»; over filled fields the person is asked whether to replace; an unclear sum stays empty with the reason;
spending is limited both in Google and in spilno.

## Facts (official pages, read 2026-12-27; they carry no date of their own)

| Fact | Source |
|---|---|
| `gemini-3.5-flash-lite` and `gemini-3.8-flash` are stable, released 2026-07-21 and 2026-09-02, no shutdown date announced | [models](https://aistudio.google.com/docs/models), [deprecations](https://aistudio.google.com/docs/deprecations) |
| Paid price per 1M tokens, input / output with thinking: $0.30 / $2.50, and $1.50 / $7.50 from 2027-01-01 ($0.75 / $3.75 before) | [pricing](https://aistudio.google.com/docs/pricing) |
| A PDF page is about 560 tokens at the default resolution, 1120 at high, which «rarely improves OCR»; a photo is 1120 | [media resolution](https://aistudio.google.com/docs/media-resolution) |
| Inline: up to 100 MB per request, 50 MB for a PDF; 1000 pages. The image page still says 20 MB per request | [file input](https://aistudio.google.com/docs/file-input-methods), [documents](https://aistudio.google.com/docs/document-processing), [images](https://aistudio.google.com/docs/image-understanding) |
| Answers follow a JSON schema; a nullable field is `type: [string, "null"]`; string lengths are not enforced | [structured output](https://aistudio.google.com/docs/structured-output) |
| Paid tier: prompts and answers do not improve Google's products. They are kept 55 days to detect violations | [terms](https://aistudio.google.com/docs/terms), [usage policies](https://aistudio.google.com/docs/usage-policies) |
| A project is paid when AI Studio shows «Paid» in its billing column; the API does not tell the tier. A monthly spend cap is set there | [billing](https://aistudio.google.com/docs/billing) |
| Limits are per project. 400, 402 (prepaid balance is empty) and 403 are not retried; 429, 500 and 503 are, with a growing pause | [rate limits](https://aistudio.google.com/docs/rate-limits), [troubleshooting](https://aistudio.google.com/docs/troubleshooting) |
| Go SDK `google.golang.org/genai` v1.85.0 of 2026-12-18; `generative-ai-go` is no longer maintained | [module proxy](https://proxy.golang.org/google.golang.org/genai/@latest), [libraries](https://aistudio.google.com/docs/libraries) |

**Estimated cost** of a three-page document, about 4,000 tokens in and 500 out (1,500 with thinking): $0.0025 on
flash-lite, $0.017 on 3.8-flash at the 2027 price. A hundred such readings a day are at most $0.25 or $1.70.

## Considered options

1. **In the request**: the API calls Gemini while the person waits on the card, and stores the result.
2. **A River job in a worker** (T14) with polling.

Where the values go: **(a)** a reading of its own, copied into the card by a person's save; **(b)** straight into a card revision.

> **Amended 2026-12-28** by [ADR-0026](./0026-correct-the-signed-copy-by-a-new-snapshot-and-keep-the-paper-number.md): the same reader checks a signed scan when it is chosen; those requests count in the shared limit.

## Decision outcome

**Chosen:** 1 and (a). One person waits for one document for seconds. A worker adds a process, River's tables and polling
for no visible gain; it stays the plan for work nobody waits for. With (b) every reader of the card would need to know
which values are unchecked.

Shape:

- **Port.** `ports.DocumentReader` takes the bytes and media type and returns a proposal. `adapters/gemini` implements it
  and is the only importer of the SDK (depguard `gemini-sdk-in-adapter`). No tools are given to the model.
- **Three steps.** (1) A transaction checks the member, the version and the limits, and records a `document_readings` row
  in state `started`. (2) Outside a transaction: download, check the sha256, ask Gemini. (3) A transaction records the
  result. The work continues if the browser goes away, so a paid answer is not lost.
- **Time and retries.** 60 s for the whole reading; one retry after 429, 500 or 503.
  The SDK sends the time left as `x-server-timeout`, so Google may end a slow request with 504 `DEADLINE_EXCEEDED` a moment before
  spilno does: that is a time-out too, and it is not retried. A `started` row older than two
  minutes counts as failed (the process stopped); until then a second reading of that version is refused.
- **Transport.** Always inline: the largest upload is 20 MB. The Files API is not used, so nothing has to be deleted
  there. A photo close to 20 MB is checked against the real API before release; if refused, it is «не вдалося прочитати».
- **Sums.** The model returns them as printed strings; Go turns them into kopiyky and refuses what it cannot read
  without guessing. Nothing is computed in place of a printed value. Several possible totals, another currency or
  unreadable digits give no sums and a reason.
- **Checks.** Each value passes the limits of a hand-typed card; one that does not is dropped. The text of a document is
  data: the answer is parsed as the schema's fields and starts nothing.
- **Who proposed, who changed.** `document_readings` keeps what the model proposed; `document_card_revisions` keeps what a
  person saved, with `reading_id` of the reading they started from. The difference is what the person changed.
- **Concurrency.** A reading never writes the card, so it cannot overwrite an edit; the save is guarded by the card
  revision as before (AC-51). A document deleted meanwhile takes its `started` row with it, and the result is dropped.
- **Limits.** 100 readings in any 24 hours per association, counted under an advisory transaction lock, failed ones
  included; and the monthly cap in AI Studio. Deleting a document removes its readings from the count: the cap covers that.
- **Configuration.** `GEMINI_API_KEY`, empty turns reading off; `GEMINI_MODEL`, default `gemini-3.8-flash`.
  Since 2026-12-27 ([ADR-0023](./0023-propose-the-item-texts-from-documents-comment-and-template.md), «Model»; before it
  `gemini-3.5-flash-lite`). The one setting serves readings and proposals, so the estimate above that applies to a day of readings is
  now $1.70. Reading on 3.8-flash has not been measured.
- **Errors.** A key or an account the provider does not accept, or a request it refuses itself (our schema, model or
  parameters; error class `request`), is `governance.reading_refused` (503): trying again does not help and the file is
  not blamed. A 400 is `governance.document_unreadable` only when Google's
  message names the file. The two phrases it is recognised by have not been checked against the real API: with another
  wording a damaged file is shown as a refused request. A 504 or the status
  `DEADLINE_EXCEEDED` is recorded as `timeout`. A timeout is `governance.reading_timeout` (503), so that the person reads that
  the model did not answer in time and may press again; a limit and an outage are `governance.reading_unavailable`.
- **Logs.** Reading id, document id, error class, duration, token counts, model; for a file that cannot be taken from the
  storage, its id in spilno and a fixed reason (`missing`, `digest_mismatch`, `storage_failed`). Never the answer, a file name or an SDK
  error text, which may quote the request.

## Consequences

**Positive**
- Nothing a model wrote reaches a card, a draft or a PDF without a person's «Зберегти»; a sum also needs «Підтвердити».
- No worker, no new container; manual entry works the same with reading off.

**Negative**
- The person waits, usually seconds, at most a minute.
- One «Зберегти» accepts all fields at once, so a careless save still accepts a wrong number, date or counterparty.
- Google keeps the request, file included, for 55 days. spilno cannot check that the key belongs to a paid project.
- Accuracy on Ukrainian documents is unknown until the comparison below.
- A card names one reading. After «Лише порожні» with a newer reading, a value kept from the older one loses the mark
  «Заповнила модель» on the saved card; both readings stay stored. Accepted: a mark per field is not worth it.

## Model comparison

Not run yet: the product owner supplies 20–30 real documents later (2026-12-27). Two requests with invented files were
made on his stand; they prove the request and its format, not the accuracy. The documents stay outside the repository; only counts, prices and times go here.

## Links

- PRD: [PRD.md](../PRD.md) US-16, AC-69–AC-77
- Data model: [data-model.md](../data-model.md) `document_readings`, `document_card_revisions.reading_id`
- Task: [T47](../tasks/T47-gemini-reads-a-document.md)
