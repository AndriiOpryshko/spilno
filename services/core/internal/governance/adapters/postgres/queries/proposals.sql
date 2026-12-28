-- Proposals of the texts of an item (ADR-0023). Every query filters by association_id explicitly (ADR-0015).

-- name: ProposalRunning :one
-- A row a stopped process left in 'started' counts as failed after two minutes (AC-93).
SELECT EXISTS (
    SELECT 1 FROM decision_proposals
    WHERE association_id = sqlc.arg(association_id) AND agenda_item_id = sqlc.arg(agenda_item_id)
      AND state = 'started' AND created_at > now() - interval '2 minutes'
)::bool;

-- name: InsertProposal :exec
INSERT INTO decision_proposals (id, association_id, agenda_item_id, template_id, state, model, person_input,
                                created_by_member_id)
VALUES (sqlc.arg(id), sqlc.arg(association_id), sqlc.arg(agenda_item_id), sqlc.narg(template_id), 'started',
        sqlc.arg(model), sqlc.narg(person_input), sqlc.arg(created_by_member_id));

-- name: FinishProposal :one
-- A template deleted while the model was asked is stored as none; the lock keeps it until the row refers to it.
UPDATE decision_proposals SET
    state = sqlc.arg(state), error_class = sqlc.narg(error_class),
    template_id = (SELECT t.id FROM decision_templates t
                   WHERE t.association_id = sqlc.arg(association_id) AND t.id = sqlc.narg(template_id) FOR KEY SHARE),
    questions = sqlc.narg(questions), clarifications = sqlc.narg(clarifications),
    input_tokens = sqlc.arg(input_tokens), output_tokens = sqlc.arg(output_tokens),
    duration_ms = sqlc.arg(duration_ms), finished_at = now()
WHERE decision_proposals.association_id = sqlc.arg(association_id) AND decision_proposals.id = sqlc.arg(id)
  AND decision_proposals.state = 'started'
RETURNING template_id, finished_at;

-- name: ListOfferedProposals :many
-- The latest succeeded proposal of each item of the protocol, unless it was rejected or a wording was saved after it
-- (AC-93). Whether its documents are still on the item is the caller's to check.
SELECT latest.id, latest.agenda_item_id, latest.template_id, latest.questions, latest.clarifications,
       latest.person_input, latest.finished_at
FROM (
    SELECT DISTINCT ON (p.agenda_item_id) p.id, p.agenda_item_id, p.template_id, p.questions, p.clarifications,
           p.person_input, p.finished_at, p.rejected_at
    FROM decision_proposals p
    JOIN agenda_items i ON i.id = p.agenda_item_id AND i.association_id = p.association_id
    WHERE p.association_id = sqlc.arg(association_id) AND i.protocol_id = sqlc.arg(protocol_id)
      AND p.state = 'succeeded' AND p.questions IS NOT NULL AND p.finished_at IS NOT NULL
    ORDER BY p.agenda_item_id, p.created_at DESC, p.id DESC
) latest
WHERE latest.rejected_at IS NULL
  AND NOT EXISTS (SELECT 1 FROM agenda_item_versions v
                  WHERE v.association_id = sqlc.arg(association_id) AND v.agenda_item_id = latest.agenda_item_id
                    AND v.created_at > latest.finished_at);

-- name: RejectProposal :execrows
UPDATE decision_proposals SET rejected_at = COALESCE(rejected_at, now())
WHERE association_id = sqlc.arg(association_id) AND agenda_item_id = sqlc.arg(agenda_item_id) AND id = sqlc.arg(id);

-- name: NegatePositionsAfter :exec
-- With RestorePositions moves the later items down: uq_agenda_items_protocol_position is checked row by row, so they
-- leave the range first. The caller holds the protocol's row lock.
UPDATE agenda_items SET position = -position
WHERE association_id = sqlc.arg(association_id) AND protocol_id = sqlc.arg(protocol_id) AND position > sqlc.arg(position);

-- name: RestorePositions :exec
UPDATE agenda_items SET position = -position + sqlc.arg(shift)::smallint
WHERE association_id = sqlc.arg(association_id) AND protocol_id = sqlc.arg(protocol_id) AND position < 0;

-- name: ListProposalQuestions :many
SELECT id, questions FROM decision_proposals
WHERE association_id = sqlc.arg(association_id) AND id = ANY(sqlc.arg(ids)::uuid[]) AND questions IS NOT NULL;

-- name: KeepSharedProposals :exec
-- Before an item is deleted: a proposal of it that a wording of another item was taken from, and that reported facts
-- the preview marks there (AC-87), moves to that item. It is older than that wording, so it is not offered again.
UPDATE decision_proposals p
SET agenda_item_id = (SELECT v.agenda_item_id FROM agenda_item_versions v
                      WHERE v.association_id = p.association_id AND v.proposal_id = p.id
                        AND v.agenda_item_id <> p.agenda_item_id
                      ORDER BY v.created_at, v.id LIMIT 1)
WHERE p.association_id = sqlc.arg(association_id) AND p.agenda_item_id = sqlc.arg(agenda_item_id)
  AND jsonb_path_exists(p.questions, '$[*].remarks[*] ? (@.kind == "in_template" || @.kind == "nowhere")')
  AND EXISTS (SELECT 1 FROM agenda_item_versions v
              WHERE v.association_id = p.association_id AND v.proposal_id = p.id
                AND v.agenda_item_id <> p.agenda_item_id);
