# Changelog — protocol-pdf

> Written after the feature shipped, from PR #109, #114 and the documents of this folder.

## protocol-pdf — vote on a protocol, number it and print it

**PRs:** #109, #114. **Release:** 0.5.0 (not published on 2026-12-28).

**What:** a finished чернетка becomes a проєкт протоколу with a PDF, and the board votes on it in spilno. Finishing the vote gives the number and makes the PDF для підпису from the same content. The number and the date can be corrected, and all protocols renumbered by date.

**Why:** a protocol could be neither voted on, numbered nor printed ([ADR-0024](../board-protocol/adr/0024-make-the-protocol-pdf-in-the-request-and-open-the-vote-with-it.md)).

**API** ([contract](./contracts/openapi.yaml), new or changed operations):

- `GET /governance/associations/{association_id}/protocols/renumbering` (`getProtocolRenumbering`)
- `POST /governance/associations/{association_id}/protocols/renumbering` (`renumberProtocols`)
- `PUT /governance/associations/{association_id}/protocols/{protocol_id}/number` (`setProtocolNumber`)
- `PUT /governance/associations/{association_id}/protocols/{protocol_id}/date` (`setProtocolDate`)
- `GET /governance/associations/{association_id}/protocols/{protocol_id}/date-change` (`getProtocolDateChange`)
- `POST /governance/associations/{association_id}/protocols/{protocol_id}/poll-rounds` (`startPollRound`)
- `POST /governance/associations/{association_id}/protocols/{protocol_id}/poll-rounds/{round_number}/finish` (`finishPollRound`)
- `PUT /governance/associations/{association_id}/protocols/{protocol_id}/poll-rounds/{round_number}/votes` (`castPollVote`)
- `POST /governance/associations/{association_id}/protocols/{protocol_id}/return-to-draft` (`returnProtocolToDraft`)

**Operational notes:**

- Migration: `00074`, applied at start. Its rollback keeps the previews but marks them void with number 0.
- Not here yet: uploading the signed copy and withdrawing a protocol.

**Acceptance criteria:** 26, listed in [PRD §5](./PRD.md#5-acceptance-criteria). **Known follow-ups:** [PRD §8](./PRD.md#8-open-questions).
