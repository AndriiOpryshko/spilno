---
status: Accepted
owner: "Andrii Opryshko"
reviewers: []
updated_at: "2026-12-28"
feature_size: L
stage: "04-05"
ticket: ""
---

# 0023 — Propose the texts of an item from its documents, a comment and a template

- **Status:** Accepted
- **Date:** 2026-12-27
- **Deciders:** Andrii Opryshko (product owner), with Claude
- **Amends:** [ADR-0011](./0011-store-decision-text-as-fragments-with-slot-placeholders.md) (two fragment kinds, no slots from a model's text), [ADR-0020](./0020-bind-values-in-the-decision-text-to-document-cards.md) (computed sums), [ADR-0004](./0004-use-gemini-api-for-document-reading-and-drafting.md) and [ADR-0006](./0006-run-background-work-in-worker-via-river-queue.md) (no conversation, no job)

## Context

Task D lets Gemini write what a member of the board writes by hand. The product owner gave 33 protocols of his with the
documents behind them (outside the repository). They show:

- an item has three texts: what was reported and why, what was proposed, what was decided. The last two differ by chance, but sometimes on purpose;
- unrelated invoices get a question and a vote each; one purchase with several documents gets one question;
- a sum is often not on any card: a sum of documents, a balance, or the building's share of a cost common to several associations;
- the share is computed from two areas (this building / all buildings) and only printed as a percent with two decimals. Computing from the printed percent gives another sum;
- who pays, from which money, and why is in no document. The first two repeat from protocol to protocol, the reason comes from a person.

Product owner, 2026-12-27: propose also with unconfirmed sums; the files of the item go to Google; a comment before the
request says what is wanted; saved templates, picked or chosen by the model; the proposal is shown beside the person's text;
«запропонував» and «вирішили» are two texts; the model may divide documents into questions; the share comes from the areas.

## Decision drivers

- The model never decides a sum. A number that did not come from a card is never unnoticed.
- Nothing enters a protocol without a person's press.
- The text of a file, a card and a comment is data, not an instruction.

## Considered options

1. **Fragments by a schema**: the model answers with its words and references; spilno puts in and computes the values.
2. **Ready text**, searched for numbers afterwards and compared with the cards.
3. **Fixed templates with blanks**, no model.

Transport: **(a)** in the request, as a reading (ADR-0021); **(b)** a job in a worker.

## Decision outcome

**Chosen:** 1 and (a). With 2 a wrong digit has to be recognised; with 1 it has no place to appear except as plain text,
which is searched. 3 does not cover the variety of the real protocols. One person waits for one answer.

Shape:

- **Three texts.** `report` (розгляд), `motion` (запропонував) and the existing `fragments` (вирішили), each a list of
  fragments, saved together as one wording. «Перед PDF», «було / стало» and the ban on unlinking a used document look at all three.
- **Two new fragments.** `{computed: {terms: [{document, field, sign}], share?}}` is a sum of card sums, plus or minus, and
  optionally the share of it. `{share: {part, whole}}` prints the percent. `part` and `whole` are areas in hundredths of a square
  metre, copied from the template: a later change of the template does not change a text. The value is computed from the current
  cards on each read, in integers, rounded half up to a kopiyka once, at the end. It is «не підтверджено» while any of its
  documents is, and missing while any term is missing or the result is not positive. Go and the web share one test table.
- **Comment.** «Ваш опис» of the item. No conversation: `createAssistantTurn` and `listAssistantTurns`,
  never more than stubs, leave the contract. The tables stay with their data.
- **Template** (`decision_templates`): a name, a text of context (who pays, from which money, usual wording), and optionally the two areas
  with the document they come from. At most 20 of 2,000 characters per association. The form offers three beginnings to fill in.
  With «Підібрати автоматично» all of them go into the request and the answer names the one used. A refinement with no
  template picked sends only the one of the refined proposal, and none when that proposal used none or its template was deleted, so that
  another building's areas never replace it unnoticed, however many refinements follow. spilno writes the number and date of the
  basis document into the text as text.
- **Request.** The files of the item's documents in their newest versions, inline, at most 10 files and 40 MB; the values of their
  cards; the item's name, comment and present texts; the templates. Documents are called `D1`, `D2`, never by id. Not sent: names of the board,
  other items, other documents, the file of the template's basis. The speaker is the головуючий, inserted as a meeting fact.
- **Clarifying instead of a chat** (product owner, 2026-12-27). Beside a proposal the model may ask up to three short questions about what is in
  no document, comment or template; the unknown place in the text is `___`, never a guess. The person may answer them, write «Що змінити»,
  and press «Оновити пропозицію»: an ordinary request (same limit, files and checks) that also carries the proposal being refined and what the person
  wrote in this and earlier rounds, at most 8,000 characters, oldest dropped first. The result is a new proposal; a failed one leaves the earlier one offered. A chat would
  leave the person to find which message holds the text, and most questions are answered once by a template.
- **Answer.** One to ten questions, each with its documents, a name and the three texts. A reference is kept only when it names a
  document of this item and a field its card holds; anything else becomes `___` and is reported.
  So does a sum that counts a document's money twice: of each document the terms must come to its net, its VAT or both, with one sign
  (total is both), and no value stands twice. A text a person saved is not checked so.
  A document of the item that a text refers to and the question did not list is added to its documents.
- **Wire format** (since 2026-12-28). Each text is one string with its references in braces: `{D1.number}` (also `date`, `counterparty`,
  `counterparty_code`, `net`, `vat`, `total`); card sums added or subtracted, `{D2.total - D1.total}`; the share, `{share(D1.total + D2.total)}`;
  `{share_percent}`, `{basis_number}` and `{basis_date}` (of the template's basis document), `{meeting_date}` and `{chair}`. A reference to a
  sum (net, vat, total, their sums, a share) may end with ` in_words` inside the braces: spilno adds the sum in words
  ([ADR-0024](./0024-make-the-protocol-pdf-in-the-request-and-open-the-vote-with-it.md)). On any other reference it is a bad reference. The schema holds
  strings only, all required, no enum. The parser is strict: spaces inside braces pass, another letter case does not. Anything else in
  braces, an empty pair and a brace without its pair are a bad reference: «___» and a remark, and what stood there reaches
  no stored text, error or log (the hand run prints it). Nothing nests: a reference runs from «{» to the next brace, and a «{» with no
  «}» there takes with it only the Latin letters, digits, dots, underscores and parentheses right after it. A text over 20,000
  characters makes the answer malformed. The name and the clarifications hold no references: a braced run or a brace there is «___»,
  in the name with a remark. Only the model's answer is parsed. The texts we send (the item's present ones
  and `earlier_proposal`) are written in the same notation, a typed brace as a parenthesis; card values, the comment, templates and
  answers stay data in the JSON as they are.

  Why not a list of pieces, as until then: one flat shape for every kind can require only `kind`, and in 2 of 10 answers of the third run
  (below) value pieces came without document and field. The first run, on the older schema and instruction, had none; what exactly
  set it off is not established. The alternative was `anyOf` with required fields per kind. Google's docs support it and advise
  self-contained branches, but give no numbers for the limits on «total states, branching paths» that make a schema refused, and it
  keeps the long answers.
- **Opening and joints** (only in a model's answer, never in a saved text), before the facts are searched. spilno writes
  «Доповідач: » and the chair at the start of the report and cuts what the model wrote of it; `earlier_proposal` carries the report
  without it. A bad reference in that opening is not part of the cut: it stays as «___» and is reported, and what follows it stays as
  written. A currency typed after an inserted sum is dropped, since the value is printed with it («тис. грн» stays and is reported),
  and so is «%», «відсоток» or «процент» after an inserted percent.
  Words and «___» get a space from a value, punctuation joins it, doubled spaces, «..» (not between digits) and long runs of underscores shrink, a heading word with a
  colon is cut, and Latin look-alikes inside a Cyrillic word become Cyrillic.
- **Display.** After a value whose printed words end with a full stop (the initials of the chair or of a company), one full stop typed
  next is not printed; an ellipsis stays. The value can change, so this is a rule of showing, for the screen and the PDF, not of the
  fragments.
- **Invisible characters** of a model's texts, name and clarifications (format characters, combining marks such as a stress, private
  use) are dropped, with «й» and «ї» put together first; a no-break space stays. The comment, answers and template are searched in the
  same form and stored as they are.
- **Facts in plain text.** `domain` looks for digits and number symbols (½, ²), months, number words, multipliers and fractions (тис, млн, половина,
  удвічі, двічі, подвоєно, вчетверо, півмільйона, п'ятиденний), number words also without their apostrophe, names in «» and after a
  legal form (ТОВ, ТзОВ, ПП, ФОП, ОСББ, ПАТ, ДП, КНП, Товариство), and «без ПДВ», also in words, beside a document with ПДВ.
  Each is reported with where it was found: the comment (or an answer), the template, or nowhere. A number directly beside an inserted sum
  is always «nowhere», whoever wrote the same elsewhere, because there it changes the sum. A name of a
  person without a legal form is not recognised, nor are an ordinal («другого»), letters typed as digits («ЗОО»), a Roman numeral in
  letters or a Latin «TOB».
- **Three steps** of ADR-0021: a transaction that checks and records `started`; the request; a transaction that records the result
  (`decision_proposals`). The same client, key, model, 60 s, single retry, error classes and fake.
  A proposal asks for `thinkingLevel` LOW: a person waits, `gemini-3.8-flash` thinks on «medium» by default and Google names «low»
  for work sensitive to cost and latency ([thinking](https://aistudio.google.com/docs/thinking), read 2026-12-28;
  `gemini-3.5-flash-lite` takes it too, its default is «minimal»). The run below shows no loss of quality. A reading sends
  no level and keeps the model's default, since readings are not measured.
  `thinkingLevel` limits `GEMINI_MODEL` to models that take it; `gemini-3.8-flash` and `gemini-3.5-flash-lite` do. Readings and proposals share the
  limit of 100 in 24 hours. One proposal of an item runs at a time.
- **Taking it.** One question: the web puts the texts into the form, «Зберегти» stores them with `proposal_id`. Several: one press applies
  them in one transaction, the first to this item, the others to new items after it, with their documents moved. The name is
  taken only when the item has none. The earlier wording stays in history.
- **What changed meanwhile.** The proposal never writes a wording, so it overwrites nothing. A changed card needs nothing, the
  references show the current one. When a document of the proposal has left the item the proposal is outdated and is not offered.
  It is offered until a wording is saved after it or a person rejects it.
- **ЄДРПОУ of the counterparty** is a field of the card, filled by a reading and usable in a text. Exactly eight digits: a ten-digit number is a
  person's tax number and is refused.
- **Logs.** Proposal, item and association id, class, duration, tokens, model, counts of files and questions. No text of any kind.

## Consequences

**Positive**
- A sum in a proposed text always comes from a card or from arithmetic over cards that spilno did.
- The same share gives the same kopiyka as the other associations' calculations.

**Negative**
- The whole files go to Google, with whatever personal data they hold. The (i) at the button says so; a bank statement should not be linked to an item.
- The model sees the numbers in the files, so it can type one. The search finds it by form, not by meaning; the wrong *document* for a sum is only visible to a person.
- The name of an item stays plain text without sums and numbers, unlike the owner's old protocols, where a sum in the title could go stale.
- A company name is inserted as written on the card, never declined, so the texts are built around the nominative.
- Quality is known only from invented cases until the owner uses it.

**Facts of the hand run**, 10 invented cases:

| Date, instruction | Model | Cases passed | Estimated cost | Time of an answer |
|---|---|---|---|---|
| 2026-12-27, first | gemini-3.5-flash-lite | 4 of 10 | $0.0254 | 1.2–3.8 s |
| 2026-12-27, first | gemini-3.8-flash | 7 of 10 | $0.1198 | 8–26 s |
| 2026-12-28, second | gemini-3.8-flash | 7 of 10 | $0.1091 | 14–31 s, one time-out |
| 2026-12-28, one-line format, LOW | gemini-3.8-flash | 8 of 10 | $0.0296 | 3–11 s |

All sums were right on 2026-12-27. On 2026-12-28 cases 02 and 08 lost references (08 also gave one question instead of two, so
its sum check failed), and 05 got no answer in 59 s: recorded as `provider`, since Google's 504 was not yet read as a time-out.
The wire format above with the LOW level lost no reference in 19 answers: the ten cases once, and 02, 05 and 08 three times more.
Its misses were the check's: a motion and a decision word for word the same, and «за листопад», a true fact of the invoice. The
check now allows both, and with it all 19 saved answers pass; the ten of the full run are kept as a test.

**Model** (product owner, 2026-12-27): `gemini-3.8-flash` is the default for readings and proposals, one setting for both.
On the ten cases it passed 7 against 4, and its three misses were true remarks about numbers no card holds; it costs about
five times more and takes longer. An installation with `GEMINI_MODEL` set keeps its own. Reading a document on it has not
been measured.

**Neutral**
- Price of one proposal, measured on the invented cases: about 2,600 tokens in and 270 out, thinking
  included. That is $0.003 on 3.8-flash until 2026-12-31 and about $0.006 from 2027-01-01 (prices in ADR-0021). Real files
  with more pages cost more. The limit of 100 a day is then about $0.60 for proposals of this size.

## Links

- PRD: [PRD.md](../PRD.md) US-17, AC-26, AC-84–AC-97
- Data model: [data-model.md](../data-model.md) `decision_templates`, `decision_proposals`, `agenda_item_versions`
- Task: [T48](../tasks/T48-gemini-proposes-the-item-texts.md)
