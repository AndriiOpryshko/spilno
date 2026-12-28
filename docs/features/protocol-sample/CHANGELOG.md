# Changelog — protocol-sample

> Written before the merge, from the branch `feat/protocol-sample` and the documents of this folder.

## protocol-sample — samples, layouts and a preview of the whole protocol

**PRs:** #113 (draft). **Release:** not released.

**What:** «Перегляд» shows a чернетка as the PDF of the vote, with marks. «Зразки» (former «Шаблони») hold the three texts of an item with named variables, and several can be added to a protocol at once. «Вигляд протоколу» keeps up to 10 layouts of the association beside the standard one. «Зі старого протоколу» makes samples and a layout from a `.docx`, a PDF, pasted text or a scan and can keep the original. Texts may hold tables.

**Why:** a шаблон was only a hint, and the whole protocol was first seen in its PDF ([ADR-0025](../board-protocol/adr/0025-keep-samples-and-the-layout-as-text-with-named-variables.md)).

**API** (live contract `services/core/api/openapi.yaml`; under `/governance/associations/{association_id}`):

- `GET /protocols/{protocol_id}/preview` (`previewProtocol`)
- `PUT /protocols/{protocol_id}/layout` (`setProtocolLayout`)
- `GET /protocol-layouts`, `POST /protocol-layouts` (`listProtocolLayouts`, `createProtocolLayout`)
- `PUT /protocol-layouts/{layout_id}`, `DELETE /protocol-layouts/{layout_id}` (`saveProtocolLayout`, `deleteProtocolLayout`)
- `POST /sample-previews` (`previewSample`)
- `POST /example-readings` (`readExample`)
- `POST /sample-compositions` (`composeSamples`)
- `POST /scan-compositions` (`composeSamplesFromScan`)
- `POST /example-files` (`keepExampleFile`)

Changed: `createDecisionTemplate` and `saveDecisionTemplate` take the three texts and `facts_confirmed`; a template and a layout name their `example_file`; the list of templates says `composing_available`; `addAgendaItem` takes `template_ids`; an item has `template_id`, a protocol `layout_id`; `downloadFile` also serves a kept `.docx`.

**Operational notes:**

- Migrations `00075`–`00080`, applied at start; only additions, no backfill. Take a dump of the database before the merge.
- What rollback does:
  - `00080`, `00079`, `00076` drop their indexes.
  - `00078` drops `agenda_items.template_id` and the three texts and `example_file_id` of templates: the texts of samples are lost. A sample without a note stays as a template with an empty note.
  - `00077` drops `sample_compositions`: past compositions no longer count towards the daily limit.
  - `00075` drops `protocols.layout_id` and `protocol_layouts`: every layout of the association is lost.
- A rollback leaves on Drive what was uploaded, and leaves the rows of originals in `files`. A round voting at that time keeps its layout in `frozen`, which the previous program does not read: its final PDF is printed with the standard layout. Finish or return such votes first.
- Settings: none new.
- New requests to Google: compositions of samples (the shown text, or a whole scan), counted in the shared limit of 100 in 24 hours; a proposal now also sends the three texts of samples ([privacy](../../privacy.md)).
- New files on Drive: kept originals in `spilno/Зразки`; they go to the trash when nothing names them.
- Not here: fonts, margins and column widths as settings, merged cells, examples from `.doc`.

**Acceptance criteria:** 21, listed in [PRD §5](./PRD.md#5-acceptance-criteria) (parent AC-119–AC-135 and the changed AC-87, AC-90, AC-91, AC-94). **Known follow-ups:** [PRD §8](./PRD.md#8-open-questions).
