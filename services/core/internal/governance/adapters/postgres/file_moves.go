package postgres

import (
	"context"
	"encoding/hex"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/adapters/postgres/sqlcgen"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/ports"
)

// FileMoves keeps the copies of a move on the transaction in ctx.
type FileMoves struct{}

var _ ports.FileMoveRepository = FileMoves{}

func NewFileMoves() FileMoves { return FileMoves{} }

func (FileMoves) Total(ctx context.Context, association uuid.UUID) (int, int64, error) {
	q, err := queries(ctx)
	if err != nil {
		return 0, 0, err
	}
	r, err := q.StoredFilesSummary(ctx, uuidOf(association))
	return int(r.Files), r.Bytes, err
}

func (FileMoves) Copied(ctx context.Context, association uuid.UUID) (int, int64, error) {
	q, err := queries(ctx)
	if err != nil {
		return 0, 0, err
	}
	r, err := q.CopiedFilesSummary(ctx, uuidOf(association))
	return int(r.Files), r.Bytes, err
}

func (FileMoves) Problems(ctx context.Context, association uuid.UUID) ([]ports.UnreadableFile, error) {
	q, err := queries(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := q.ListFileMoveProblems(ctx, uuidOf(association))
	if err != nil {
		return nil, err
	}
	out := make([]ports.UnreadableFile, len(rows))
	for i, r := range rows {
		out[i] = ports.UnreadableFile{FileID: r.FileID.Bytes, Name: r.OriginalName, Reason: r.Problem}
		if r.DocumentID.Valid {
			id := uuid.UUID(r.DocumentID.Bytes)
			out[i].DocumentID = &id
		}
	}
	return out, nil
}

func (FileMoves) Pending(ctx context.Context, association uuid.UUID) ([]ports.FileToMove, error) {
	q, err := queries(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := q.ListFilesToMove(ctx, uuidOf(association))
	if err != nil {
		return nil, err
	}
	out := make([]ports.FileToMove, len(rows))
	for i, r := range rows {
		out[i] = ports.FileToMove{
			ID: r.ID.Bytes, DriveFileID: r.DriveFileID, SHA256: hex.EncodeToString(r.Sha256), Size: r.SizeBytes,
			MediaType: r.MediaType, ReservedID: r.ReservedID.String,
		}
	}
	return out, nil
}

func (FileMoves) Copies(ctx context.Context, association uuid.UUID) ([]ports.FileCopy, error) {
	q, err := queries(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := q.ListMovedCopies(ctx, uuidOf(association))
	if err != nil {
		return nil, err
	}
	out := make([]ports.FileCopy, len(rows))
	for i, r := range rows {
		out[i] = ports.FileCopy{ID: r.ID.Bytes, DriveFileID: r.DriveFileID, SHA256: hex.EncodeToString(r.Sha256), Size: r.SizeBytes}
	}
	return out, nil
}

func (FileMoves) Save(ctx context.Context, association uuid.UUID, m ports.FileMove) error {
	q, err := queries(ctx)
	if err != nil {
		return err
	}
	text := func(s string) pgtype.Text { return pgtype.Text{String: s, Valid: s != ""} }
	return q.SaveFileMove(ctx, sqlcgen.SaveFileMoveParams{
		FileID: uuidOf(m.FileID), AssociationID: uuidOf(association),
		DriveFileID: text(m.DriveFileID), DriveRevisionID: text(m.DriveRevisionID), Problem: text(m.Problem),
	})
}

func (FileMoves) Delete(ctx context.Context, association, file uuid.UUID) error {
	q, err := queries(ctx)
	if err != nil {
		return err
	}
	return q.DeleteFileMove(ctx, sqlcgen.DeleteFileMoveParams{AssociationID: uuidOf(association), FileID: uuidOf(file)})
}

func (FileMoves) Clear(ctx context.Context, association uuid.UUID, problemsOnly bool) error {
	q, err := queries(ctx)
	if err != nil {
		return err
	}
	if problemsOnly {
		return q.DeleteFileMoveProblems(ctx, uuidOf(association))
	}
	return q.DeleteFileMoves(ctx, uuidOf(association))
}

func (FileMoves) NotMoved(ctx context.Context, association uuid.UUID, accepted []uuid.UUID) (int, error) {
	q, err := queries(ctx)
	if err != nil {
		return 0, err
	}
	n, err := q.CountFilesNotMoved(ctx, sqlcgen.CountFilesNotMovedParams{AssociationID: uuidOf(association), Accepted: uuidsOf(accepted)})
	return int(n), err
}

func (FileMoves) Left(ctx context.Context, association uuid.UUID) ([]ports.UnreadableFile, error) {
	q, err := queries(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := q.ListLeftFiles(ctx, uuidOf(association))
	if err != nil {
		return nil, err
	}
	out := make([]ports.UnreadableFile, len(rows))
	for i, r := range rows {
		out[i] = ports.UnreadableFile{FileID: r.FileID.Bytes, Name: r.OriginalName, Reason: r.Problem, Account: r.Account}
		if r.DocumentID.Valid {
			id := uuid.UUID(r.DocumentID.Bytes)
			out[i].DocumentID = &id
		}
	}
	return out, nil
}

func (FileMoves) Switch(ctx context.Context, association uuid.UUID, accepted []uuid.UUID, from, to string) error {
	q, err := queries(ctx)
	if err != nil {
		return err
	}
	a := uuidOf(association)
	if err := q.LeaveFiles(ctx, sqlcgen.LeaveFilesParams{AssociationID: a, Account: from, Accepted: uuidsOf(accepted)}); err != nil {
		return err
	}
	if err := q.DeleteFilesLeftIn(ctx, sqlcgen.DeleteFilesLeftInParams{AssociationID: a, Account: to}); err != nil {
		return err
	}
	if err := q.SwitchFilesToCopies(ctx, a); err != nil {
		return err
	}
	return q.DeleteCopiedFileMoves(ctx, a)
}
