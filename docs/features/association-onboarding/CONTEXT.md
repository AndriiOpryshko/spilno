---
status: Living
updated_at: "2026-12-28"
---

# Domain Context — association-onboarding

Shared terms (голова правління, член правління, реєстр протоколів, справа…) are defined in
[`../board-protocol/CONTEXT.md`](../board-protocol/CONTEXT.md); this file adds only the onboarding terms.

## Glossary

- відкрити ОСББ — to create the one association of an installation from its назва, ЄДРПОУ and address, by its [адміністратор](../board-protocol/CONTEXT.md) in the browser or by `api open-association` on the server; no голова comes with the browser way ([repo ADR 0008](../../adr/0008-the-admin-configures-the-installation-in-the-browser.md)). NOT a заявка на підключення (nobody reviews it, hosted variant only).
- вимкнене ОСББ — an association the оператор has disabled with a reason: its members can only read and download the signed protocols of its реєстр протоколів, nothing changes, and the оператор can enable it again. NOT a deleted association (all data is kept); NOT a member whose term ended (that is the roster, managed by the board).
- витяг з ЄДР — the state-register extract for the association's ЄДРПОУ that names its керівник (голова правління), attached to an заявка на підключення or a запит на передачу and signed with the голова's КЕП. NOT the election protocol (a decision of the association, not the register's record).
- голова правління — the elected head of the association's board, recorded in ЄДР as its керівник; the only person who may file an заявка на підключення or a запит на передачу. NOT головуючий (a per-meeting role).
- заявка на підключення — a голова правління's request to connect an association to Спільно: ЄДРПОУ, name, address, the applicant's position and term, and the КЕП-signed витяг з ЄДР; it is очікує, схвалена or відхилена with a reason, and a rejected one may be fixed and filed again. NOT a запит на передачу (for an association already connected).
- запит на передачу — a newly elected голова правління's request to take over an association already connected to Спільно, with a КЕП-signed витяг з ЄДР naming them; on approval they join the roster and the previous голова's term ends. NOT an заявка на підключення (a new association).
- історія змін — who changed the association's settings or documents, when, and the old and new values, kept 3 years and only read ([repo ADR 0010](../../adr/0010-keep-the-history-of-changes-in-governance.md)). NOT the events on the association's card (`AssociationEvent`: what the оператор decided, AC-29); NOT an audit log (no reads, no sign-ins).
- перенесення сховища — the change of the storage account together with every file: copy, check, then switch ([repo ADR 0011](../../adr/0011-move-the-files-through-spilno-when-the-drive-account-changes.md)). It is *proposed* after the consent with another account, *runs* once a person confirms it, and *waits for a decision* when some files cannot be read. NOT a reconnect of the same account.
- новий акаунт / старий акаунт — during a move, the account the files go to and the connected one they are read from. The old account stays the storage until the switch.
- залишений файл — a file a move was finished without, because the old account no longer had it, its bytes differ from the record or Drive does not let it be downloaded. NOT deleted: it stays in that account, if it is there at all. It is listed with that account until the files move back into it, and takes no part in other moves.
- КЕП — a qualified electronic signature of a person; here, the голова's signature on the витяг з ЄДР that proves the applicant is the person the register names. NOT a Google account (which proves only an e-mail address).
- оператор — the person who runs Спільно (the product owner) and decides заявки на підключення and запити на передачу and disables or enables associations; takes no decisions of any association. NOT a член правління; NOT the управляюча компанія.
- підключене ОСББ — an association whose заявка на підключення the оператор approved (or that was set up by hand before onboarding existed): its члени правління work in Спільно and it can be вимкнене ОСББ. NOT an association with an очікує заявка (nothing is created until approval).
- реквізити ОСББ — the association's phone, mail and own bank account (IBAN and bank), kept by the board or the адміністратор. NOT the назва, ЄДРПОУ and address («Дані ОСББ»); NOT the account of the фонд; NOT a person's payment details.
- фонд — the one fund the general meeting set up: not a legal entity, its money belongs to the співвласники; it has its own bank account, which the association keeps itself or the [управляюча компанія](../board-protocol/CONTEXT.md) opens and services, paying from it only after the board's written approval, and a contribution per m² a month. NOT the association's own account; NOT the управляюча компанія (even where it services the account, the money is not its own); NOT the slot «джерело коштів» of a decision, which names where one payment comes from and is typed or read per protocol, not taken from this record.
- розбіжність імен — an advisory notice to the оператор when the applicant's typed name, the signer of the КЕП and the керівник named in the витяг з ЄДР are not the same person; it never blocks a decision by itself, but approving over it requires the оператор to name the document relied on. NOT an invalid signature (which the оператор finds while checking outside Спільно and rejects with that reason; nothing is checked at filing); NOT the extract-age warning (an extract older than 30 days, advisory and needing no document).
