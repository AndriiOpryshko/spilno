package postgres

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/adapters/postgres/sqlcgen"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/domain"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/ports"
)

func (Protocols) Lock(ctx context.Context, association, id uuid.UUID, revision int) error {
	q, err := queries(ctx)
	if err != nil {
		return err
	}
	locked, err := q.LockProtocolAtRevision(ctx, sqlcgen.LockProtocolAtRevisionParams{
		AssociationID: uuidOf(association), ID: uuidOf(id), Revision: int32(revision), //nolint:gosec // the revision the protocol was read at
	})
	if err != nil {
		return err
	}
	if len(locked) == 0 {
		return &domain.DomainError{Code: domain.CodeRevisionConflict}
	}
	return nil
}

func (Protocols) Hold(ctx context.Context, association, id uuid.UUID) (bool, error) {
	q, err := queries(ctx)
	if err != nil {
		return false, err
	}
	held, err := q.HoldProtocol(ctx, sqlcgen.HoldProtocolParams{AssociationID: uuidOf(association), ID: uuidOf(id)})
	return len(held) > 0, err
}

func (Protocols) AddPollRound(ctx context.Context, association uuid.UUID, r ports.NewPollRound) error {
	q, err := queries(ctx)
	if err != nil {
		return err
	}
	if err := insertCopy(ctx, q, association, r.Copy); err != nil {
		return err
	}
	return secondRound(q.InsertPollRound(ctx, sqlcgen.InsertPollRoundParams{
		ID: uuidOf(r.RoundID), AssociationID: uuidOf(association), ProtocolID: uuidOf(r.Copy.ProtocolID),
		ProtocolRevision: int32(r.Copy.Revision), Frozen: r.Frozen, OpenedByMemberID: uuidOf(r.Copy.ByMemberID), //nolint:gosec
	}))
}

// insertCopy stores the files and print_copies rows of a PDF.
func insertCopy(ctx context.Context, q *sqlcgen.Queries, association uuid.UUID, c ports.NewPrintCopy) error {
	sum, err := hex.DecodeString(c.Stored.SHA256)
	if err != nil {
		return err
	}
	a, by := uuidOf(association), uuidOf(c.ByMemberID)
	if err := q.InsertFile(ctx, sqlcgen.InsertFileParams{
		ID: uuidOf(c.FileID), AssociationID: a, DriveFileID: c.Stored.ID, DriveRevisionID: c.Stored.Revision,
		Sha256: sum, SizeBytes: c.Stored.Size, MediaType: c.Stored.MediaType, OriginalName: c.FileName,
		UploadedByMemberID: by,
	}); err != nil {
		return err
	}
	return secondRound(q.InsertPrintCopy(ctx, sqlcgen.InsertPrintCopyParams{
		ID: uuidOf(c.CopyID), AssociationID: a, ProtocolID: uuidOf(c.ProtocolID), ProtocolRevision: int32(c.Revision), //nolint:gosec
		Number: int4Of(c.Number), FileID: uuidOf(c.FileID), RequestedByMemberID: by,
	}))
}

func (Protocols) AddFinalCopy(ctx context.Context, association uuid.UUID, p ports.ProtocolRecord, expectedRevision int,
	from string, c ports.NewPrintCopy,
) error {
	q, err := queries(ctx)
	if err != nil {
		return err
	}
	if err := save(ctx, q, association, p, expectedRevision, from); err != nil {
		return err
	}
	a, id := uuidOf(association), uuidOf(p.ID)
	if err := q.ClosePollRound(ctx, sqlcgen.ClosePollRoundParams{MemberID: uuidOf(c.ByMemberID), AssociationID: a, ProtocolID: id}); err != nil {
		return err
	}
	if err := q.VoidPrintCopies(ctx, sqlcgen.VoidPrintCopiesParams{AssociationID: a, ProtocolID: id}); err != nil {
		return err
	}
	return insertCopy(ctx, q, association, c)
}

func (Protocols) Frozen(ctx context.Context, association, protocol uuid.UUID) (json.RawMessage, error) {
	q, err := queries(ctx)
	if err != nil {
		return nil, err
	}
	return q.GetLastPollRoundFrozen(ctx, sqlcgen.GetLastPollRoundFrozenParams{
		AssociationID: uuidOf(association), ProtocolID: uuidOf(protocol),
	})
}

func (Protocols) Numbered(ctx context.Context, association uuid.UUID) ([]ports.NumberedProtocol, error) {
	q, err := queries(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := q.ListNumberedProtocols(ctx, uuidOf(association))
	if err != nil {
		return nil, err
	}
	out := make([]ports.NumberedProtocol, len(rows))
	for i, r := range rows {
		out[i] = ports.NumberedProtocol{
			ID: uuid.UUID(r.ID.Bytes), MeetingID: uuid.UUID(r.MeetingID.Bytes), State: r.State, Revision: int(r.Revision),
			Number: int(r.Number), HeldAt: r.HeldAt.Time.UTC(), NumberedAt: r.NumberedAt.Time.UTC(),
		}
	}
	return out, nil
}

func (Protocols) ClearNumbers(ctx context.Context, association uuid.UUID, protocols []uuid.UUID) error {
	q, err := queries(ctx)
	if err != nil {
		return err
	}
	ids := make([]pgtype.UUID, len(protocols))
	for i, id := range protocols {
		ids[i] = uuidOf(id)
	}
	return q.ClearProtocolNumbers(ctx, sqlcgen.ClearProtocolNumbersParams{AssociationID: uuidOf(association), Ids: ids})
}

// secondRound turns the second PDF or round of a press that lost the race into its refusal.
func secondRound(err error) error {
	if pg, ok := errors.AsType[*pgconn.PgError](err); ok &&
		(pg.ConstraintName == "uq_print_copies_protocol_revision" || pg.ConstraintName == "uq_poll_rounds_protocol_round") {
		return &domain.DomainError{Code: domain.CodeRevisionConflict}
	}
	return err
}

func (Protocols) AddVote(ctx context.Context, association, round, item, member uuid.UUID, choice domain.VoteChoice) error {
	q, err := queries(ctx)
	if err != nil {
		return err
	}
	id, err := uuid.NewV7()
	if err != nil {
		return err
	}
	return q.InsertPollVote(ctx, sqlcgen.InsertPollVoteParams{
		ID: uuidOf(id), AssociationID: uuidOf(association), PollRoundID: uuidOf(round), AgendaItemID: uuidOf(item),
		BoardMemberID: uuidOf(member), Choice: string(choice),
	})
}

func (Protocols) ReturnToDraft(ctx context.Context, association uuid.UUID, p ports.ProtocolRecord, expectedRevision int,
	from string, eff domain.Effects, by uuid.UUID,
) error {
	q, err := queries(ctx)
	if err != nil {
		return err
	}
	if err := save(ctx, q, association, p, expectedRevision, from); err != nil {
		return err
	}
	a, id := uuidOf(association), uuidOf(p.ID)
	if eff.ClosePollRound {
		if err := q.ClosePollRound(ctx, sqlcgen.ClosePollRoundParams{MemberID: uuidOf(by), AssociationID: a, ProtocolID: id}); err != nil {
			return err
		}
	}
	if eff.VoidPrintCopy {
		return q.VoidPrintCopies(ctx, sqlcgen.VoidPrintCopiesParams{AssociationID: a, ProtocolID: id})
	}
	return nil
}

// loadPolls reads the rounds, their casts and the PDFs of the protocol into p.
func loadPolls(ctx context.Context, q *sqlcgen.Queries, a, pid pgtype.UUID, p *ports.ProtocolRecord) error {
	rounds, err := q.ListPollRounds(ctx, sqlcgen.ListPollRoundsParams{AssociationID: a, ProtocolID: pid})
	if err != nil {
		return err
	}
	at := make(map[uuid.UUID]int, len(rounds))
	for i, r := range rounds {
		at[uuid.UUID(r.ID.Bytes)] = i
		p.PollRounds = append(p.PollRounds, ports.PollRoundRecord{
			ID: uuid.UUID(r.ID.Bytes), Number: int(r.RoundNumber), Revision: int(r.ProtocolRevision),
			OpenedByMemberID: uuid.UUID(r.OpenedByMemberID.Bytes), OpenedAt: r.CreatedAt.Time.UTC(),
			ClosedByMemberID: optUUIDPtr(r.ClosedByMemberID), ClosedAt: timePtr(r.ClosedAt),
		})
	}
	votes, err := q.ListPollVotes(ctx, sqlcgen.ListPollVotesParams{AssociationID: a, ProtocolID: pid})
	if err != nil {
		return err
	}
	for _, v := range votes {
		i, ok := at[uuid.UUID(v.PollRoundID.Bytes)]
		if !ok {
			continue // a round opened since the rounds were read
		}
		p.PollRounds[i].Votes = append(p.PollRounds[i].Votes, domain.PollVote{
			ItemID: uuid.UUID(v.AgendaItemID.Bytes).String(), MemberID: uuid.UUID(v.BoardMemberID.Bytes).String(),
			Choice: domain.VoteChoice(v.Choice), At: v.CreatedAt.Time.UTC(),
		})
	}
	copies, err := q.ListPrintCopies(ctx, sqlcgen.ListPrintCopiesParams{AssociationID: a, ProtocolID: pid})
	if err != nil {
		return err
	}
	for _, c := range copies {
		p.PrintCopies = append(p.PrintCopies, ports.PrintCopyRecord{
			ID: uuid.UUID(c.ID.Bytes), Revision: int(c.ProtocolRevision), Number: intPtr(c.Number),
			RequestedByMemberID: uuid.UUID(c.RequestedByMemberID.Bytes), CreatedAt: c.CreatedAt.Time.UTC(),
			VoidedAt: timePtr(c.VoidedAt),
			File: ports.StoredDocumentFile{
				ID: uuid.UUID(c.FileID.Bytes), Name: c.OriginalName, MediaType: c.MediaType, Size: c.SizeBytes,
				SHA256: hex.EncodeToString(c.Sha256), UploadedByMemberID: optUUIDPtr(c.UploadedByMemberID),
				CreatedAt: c.FileCreatedAt.Time.UTC(),
			},
		})
	}
	return nil
}

func timePtr(v pgtype.Timestamptz) *time.Time {
	if !v.Valid {
		return nil
	}
	t := v.Time.UTC()
	return &t
}
