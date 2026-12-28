package postgres

import (
	"context"
	"encoding/hex"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/adapters/postgres/sqlcgen"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/domain"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/ports"
)

func (Protocols) Write(ctx context.Context, association uuid.UUID, p ports.ProtocolRecord, expectedRevision int, from string) error {
	q, err := queries(ctx)
	if err != nil {
		return err
	}
	return save(ctx, q, association, p, expectedRevision, from)
}

func (Protocols) SignedFiles(ctx context.Context, association uuid.UUID, ids []uuid.UUID) (map[uuid.UUID]domain.SignedFile, error) {
	q, err := queries(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := q.ListSignedFiles(ctx, sqlcgen.ListSignedFilesParams{AssociationID: uuidOf(association), Ids: uuidsOf(ids)})
	if err != nil {
		return nil, err
	}
	out := make(map[uuid.UUID]domain.SignedFile, len(rows))
	for _, r := range rows {
		id := uuid.UUID(r.ID.Bytes)
		out[id] = domain.SignedFile{
			ID: id, OriginalName: r.OriginalName, MediaType: r.MediaType, SizeBytes: r.SizeBytes, SHA256: hex.EncodeToString(r.Sha256),
			UploadedByMemberID: optUUIDPtr(r.UploadedByMemberID), CreatedAt: r.CreatedAt.Time.UTC(),
			DriveFileID: r.DriveFileID, DriveRevisionID: r.DriveRevisionID,
		}
	}
	return out, nil
}

func (Protocols) AddSignedSnapshot(ctx context.Context, association uuid.UUID, s ports.NewSignedSnapshot) error {
	q, err := queries(ctx)
	if err != nil {
		return err
	}
	a := uuidOf(association)
	if f := s.Scan; f != nil {
		sum, err := hex.DecodeString(f.SHA256)
		if err != nil {
			return err
		}
		if err := q.InsertFile(ctx, sqlcgen.InsertFileParams{
			ID: uuidOf(f.ID), AssociationID: a, DriveFileID: f.DriveFileID, DriveRevisionID: f.DriveRevisionID, Sha256: sum,
			SizeBytes: f.SizeBytes, MediaType: f.MediaType, OriginalName: f.OriginalName, UploadedByMemberID: optUUIDOf(f.UploadedByMemberID),
		}); err != nil {
			return err
		}
	}
	number := pgtype.Int4{Int32: int32(s.Number), Valid: true} //nolint:gosec // a protocol number
	if err := q.InsertSignedSnapshot(ctx, sqlcgen.InsertSignedSnapshotParams{
		ID: uuidOf(s.ID), AssociationID: a, ProtocolID: uuidOf(s.ProtocolID), ReplacesSnapshotID: optUUIDOf(s.Replaces),
		Number: number, MeetingDate: dateOf(s.MeetingDate), SchemaVersion: domain.SignedSchemaVersion,
		Snapshot: s.Payload, Fingerprint: s.Fingerprint, CreatedByMemberID: uuidOf(s.ByMemberID),
	}); err != nil {
		return secondSigned(err)
	}
	for _, e := range s.Entries {
		id, err := uuid.NewV7()
		if err != nil {
			return err
		}
		currency := pgtype.Text{String: "UAH", Valid: e.AmountKopiyky != nil}
		if err := q.InsertRegistryEntry(ctx, sqlcgen.InsertRegistryEntryParams{
			ID: uuidOf(id), AssociationID: a, SnapshotID: uuidOf(s.ID), AgendaItemID: uuidOf(e.AgendaItemID),
			Number: number.Int32, MeetingDate: dateOf(s.MeetingDate), Subject: e.Subject, Counterparty: textOf(e.Counterparty),
			AmountKopiyky: int8Of(e.AmountKopiyky), Currency: currency,
		}); err != nil {
			return err
		}
	}
	return nil
}

// secondSigned turns the second snapshot of a press that lost the race into its refusal.
func secondSigned(err error) error {
	if pg, ok := errors.AsType[*pgconn.PgError](err); ok {
		switch pg.ConstraintName {
		case "uq_protocol_snapshots_first":
			return &domain.DomainError{Code: domain.CodeProtocolLocked}
		case "uq_protocol_snapshots_replaces":
			return &domain.DomainError{Code: domain.CodeSignedCopyChanged}
		}
	}
	return err
}

func (Protocols) StartCheck(ctx context.Context, association, id, protocol uuid.UUID, model string, by uuid.UUID) error {
	q, err := queries(ctx)
	if err != nil {
		return err
	}
	return q.InsertSignedCopyCheck(ctx, sqlcgen.InsertSignedCopyCheckParams{
		ID: uuidOf(id), AssociationID: uuidOf(association), ProtocolID: uuidOf(protocol), Model: model, CreatedByMemberID: uuidOf(by),
	})
}

func (Protocols) FinishCheck(ctx context.Context, association, id uuid.UUID, o ports.ReadingOutcome) error {
	q, err := queries(ctx)
	if err != nil {
		return err
	}
	class := string(o.ErrorClass)
	return q.FinishSignedCopyCheck(ctx, sqlcgen.FinishSignedCopyCheckParams{
		ErrorClass:    pgtype.Text{String: class, Valid: class != ""},
		InputTokens:   pgtype.Int4{Int32: o.InputTokens, Valid: true},
		OutputTokens:  pgtype.Int4{Int32: o.OutputTokens, Valid: true},
		DurationMs:    pgtype.Int4{Int32: int32(o.Duration.Milliseconds()), Valid: true}, //nolint:gosec // under a minute
		AssociationID: uuidOf(association), ID: uuidOf(id),
	})
}
