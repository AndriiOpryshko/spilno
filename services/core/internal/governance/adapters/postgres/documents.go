package postgres

import (
	"context"
	"encoding/hex"
	"errors"
	"slices"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/adapters/postgres/sqlcgen"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/domain"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/ports"
)

// Documents stores the document library on the transaction in ctx.
type Documents struct{ Linked ports.LinkedDocuments }

var _ ports.DocumentRepository = Documents{}

func NewDocuments() Documents { return Documents{} }

func (Documents) List(ctx context.Context, association uuid.UUID, f ports.DocumentFilter, after *ports.MeetingKey, limit int) ([]ports.LibraryDocument, error) {
	q, err := queries(ctx)
	if err != nil {
		return nil, err
	}
	// limit is bounded by app.MaxPageSize, so it fits int32.
	arg := sqlcgen.ListLibraryDocumentsParams{
		AssociationID: uuidOf(association), Unconfirmed: f.Unconfirmed, RowLimit: int32(limit),
		Query: pgtype.Text{String: f.Query, Valid: f.Query != ""},
		Kind:  pgtype.Text{String: f.Kind, Valid: f.Kind != ""},
	}
	if after != nil {
		arg.AfterCreatedAt = pgtype.Timestamptz{Time: after.CreatedAt, Valid: true}
		arg.AfterID = uuidOf(after.ID)
	}
	rows, err := q.ListLibraryDocuments(ctx, arg)
	if err != nil {
		return nil, err
	}
	out := make([]ports.LibraryDocument, len(rows))
	for i, r := range rows {
		out[i] = libraryDocumentOf(r)
	}
	return out, nil
}

func (Documents) Get(ctx context.Context, association, id uuid.UUID) (ports.LibraryDocument, bool, error) {
	q, err := queries(ctx)
	if err != nil {
		return ports.LibraryDocument{}, false, err
	}
	r, err := q.GetLibraryDocument(ctx, sqlcgen.GetLibraryDocumentParams{AssociationID: uuidOf(association), ID: uuidOf(id)})
	if errors.Is(err, pgx.ErrNoRows) {
		return ports.LibraryDocument{}, false, nil
	}
	if err != nil {
		return ports.LibraryDocument{}, false, err
	}
	return libraryDocumentOf(sqlcgen.ListLibraryDocumentsRow(r)), true, nil
}

func (Documents) Lock(ctx context.Context, association, id uuid.UUID) (bool, error) {
	q, err := queries(ctx)
	if err != nil {
		return false, err
	}
	_, err = q.LockDocument(ctx, sqlcgen.LockDocumentParams{AssociationID: uuidOf(association), ID: uuidOf(id)})
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}

// Hold reports whether the version exists and keeps it until the transaction ends.
func (Documents) Hold(ctx context.Context, association, id uuid.UUID) (bool, error) {
	q, err := queries(ctx)
	if err != nil {
		return false, err
	}
	_, err = q.HoldDocument(ctx, sqlcgen.HoldDocumentParams{AssociationID: uuidOf(association), ID: uuidOf(id)})
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}

func linkedElsewhere(ctx context.Context, linked ports.LinkedDocuments, association uuid.UUID, ids []pgtype.UUID) (bool, error) {
	if linked == nil || len(ids) == 0 {
		return false, nil
	}
	return linked(ctx, association, idsOf(ids))
}

func (Documents) LockLinkingProtocols(ctx context.Context, association, document uuid.UUID) ([]uuid.UUID, error) {
	q, err := queries(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := q.LockProtocolsLinkingDocument(ctx, sqlcgen.LockProtocolsLinkingDocumentParams{AssociationID: uuidOf(association), DocumentID: uuidOf(document)})
	if err != nil {
		return nil, err
	}
	out := make([]uuid.UUID, len(rows))
	for i, id := range rows {
		out[i] = uuid.UUID(id.Bytes)
	}
	return out, nil
}

func (d Documents) Held(ctx context.Context, association, document uuid.UUID) (bool, error) {
	q, err := queries(ctx)
	if err != nil {
		return false, err
	}
	held, err := q.DocumentHeld(ctx, sqlcgen.DocumentHeldParams{AssociationID: uuidOf(association), DocumentID: uuidOf(document)})
	if err != nil || held {
		return held, err
	}
	return linkedElsewhere(ctx, d.Linked, association, []pgtype.UUID{uuidOf(document)})
}

func (Documents) CopyReading(ctx context.Context, association, source uuid.UUID, r ports.NewReading, p domain.ReadingProposal) error {
	q, err := queries(ctx)
	if err != nil {
		return err
	}
	return q.CopyReading(ctx, sqlcgen.CopyReadingParams{
		ID: uuidOf(r.ID), AssociationID: uuidOf(association), SourceID: uuidOf(source), DocumentID: uuidOf(r.DocumentID),
		Kind: textOf(p.Kind), Number: textOf(p.Number), DocumentDate: optDateOf(p.DocumentDate),
		Counterparty: textOf(p.Counterparty), CounterpartyCode: textOf(p.CounterpartyCode), Subject: textOf(p.Subject), DueText: textOf(p.DueText),
		NetKopiyky: int8Of(p.NetKopiyky), VatKopiyky: int8Of(p.VATKopiyky), TotalKopiyky: int8Of(p.TotalKopiyky),
		AmountsIssue: textOf(p.AmountsIssue), CreatedByMemberID: uuidOf(r.ByMemberID),
	})
}

func (Documents) Superseded(ctx context.Context, association, id uuid.UUID) (bool, error) {
	q, err := queries(ctx)
	if err != nil {
		return false, err
	}
	return q.DocumentSuperseded(ctx, sqlcgen.DocumentSupersededParams{AssociationID: uuidOf(association), ID: uuidOf(id)})
}

func (Documents) Versions(ctx context.Context, association, id uuid.UUID) ([]ports.DocumentVersion, error) {
	q, err := queries(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := q.ListDocumentVersions(ctx, sqlcgen.ListDocumentVersionsParams{AssociationID: uuidOf(association), ID: uuidOf(id)})
	if err != nil {
		return nil, err
	}
	out := make([]ports.DocumentVersion, len(rows))
	for i, r := range rows {
		out[i] = ports.DocumentVersion{
			ID: uuid.UUID(r.ID.Bytes), PreviousVersionID: optUUIDPtr(r.PreviousVersionID), CreatedAt: r.CreatedAt.Time,
		}
	}
	return out, nil
}

func (Documents) AddCard(ctx context.Context, association, document uuid.UUID, c domain.DocumentCard, by uuid.UUID) error {
	q, err := queries(ctx)
	if err != nil {
		return err
	}
	id, err := uuid.NewV7()
	if err != nil {
		return err
	}
	err = q.InsertDocumentCard(ctx, sqlcgen.InsertDocumentCardParams{
		ID: uuidOf(id), AssociationID: uuidOf(association), DocumentID: uuidOf(document),
		Revision: int32(c.Revision), // one more than the stored int4
		Kind:     textOf(c.Kind), Number: textOf(c.Number), DocumentDate: optDateOf(c.DocumentDate),
		Counterparty: textOf(c.Counterparty), CounterpartyCode: textOf(c.CounterpartyCode), Subject: textOf(c.Subject), DueText: textOf(c.DueText),
		Description: textOf(c.Description),
		NetKopiyky:  int8Of(c.Net.Kopiyky), VatKopiyky: int8Of(c.VAT.Kopiyky), TotalKopiyky: int8Of(c.Total.Kopiyky),
		NetConfirmedByMemberID: chairOf(c.Net.ConfirmedBy), NetConfirmedAt: timestamptzOf(c.Net.ConfirmedAt),
		VatConfirmedByMemberID: chairOf(c.VAT.ConfirmedBy), VatConfirmedAt: timestamptzOf(c.VAT.ConfirmedAt),
		TotalConfirmedByMemberID: chairOf(c.Total.ConfirmedBy), TotalConfirmedAt: timestamptzOf(c.Total.ConfirmedAt),
		AmountsState: string(c.State), CreatedByMemberID: uuidOf(by), ReadingID: chairOf(c.ReadingID),
	})
	if pg, ok := errors.AsType[*pgconn.PgError](err); ok && pg.Code == "23505" {
		return &domain.DomainError{Code: domain.CodeDocumentCardConflict}
	}
	return err
}

func (Documents) Cards(ctx context.Context, association uuid.UUID, documents []uuid.UUID) ([]domain.CardRevision, error) {
	q, err := queries(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := q.ListCardRevisions(ctx, sqlcgen.ListCardRevisionsParams{AssociationID: uuidOf(association), DocumentIds: uuidsOf(documents)})
	if err != nil {
		return nil, err
	}
	out := make([]domain.CardRevision, len(rows))
	for i, r := range rows {
		card := libraryDocumentOf(sqlcgen.ListLibraryDocumentsRow{
			Revision: pgtype.Int4{Int32: r.Revision, Valid: true}, Kind: r.Kind, Number: r.Number, CardDate: r.CardDate,
			Counterparty: r.Counterparty, CounterpartyCode: r.CounterpartyCode, Subject: r.Subject, DueText: r.DueText, Description: r.Description,
			NetKopiyky: r.NetKopiyky, VatKopiyky: r.VatKopiyky, TotalKopiyky: r.TotalKopiyky,
			NetConfirmedByMemberID: r.NetConfirmedByMemberID, NetConfirmedAt: r.NetConfirmedAt,
			VatConfirmedByMemberID: r.VatConfirmedByMemberID, VatConfirmedAt: r.VatConfirmedAt,
			TotalConfirmedByMemberID: r.TotalConfirmedByMemberID, TotalConfirmedAt: r.TotalConfirmedAt,
			AmountsState: pgtype.Text{String: r.AmountsState, Valid: true},
		}).Card
		out[i] = domain.CardRevision{DocumentID: r.DocumentID.Bytes, Card: card, At: r.CreatedAt.Time}
	}
	return out, nil
}

func (Documents) Uses(ctx context.Context, association uuid.UUID, documents []uuid.UUID) (map[uuid.UUID][]ports.DocumentUse, error) {
	q, err := queries(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := q.ListDocumentUses(ctx, sqlcgen.ListDocumentUsesParams{AssociationID: uuidOf(association), DocumentIds: uuidsOf(documents)})
	if err != nil {
		return nil, err
	}
	out := map[uuid.UUID][]ports.DocumentUse{}
	for _, r := range rows {
		id := uuid.UUID(r.DocumentID.Bytes)
		out[id] = append(out[id], ports.DocumentUse{ProtocolID: uuid.UUID(r.ProtocolID.Bytes), HeldAt: r.HeldAt.Time, State: r.State})
	}
	return out, nil
}

// Delete locks every version before it looks for references: a link, value or new version being written holds the
// row it refers to, so it has either committed by then or waits and finds the row gone.
func (d Documents) Delete(ctx context.Context, association, id uuid.UUID, forget ports.Forget) ([]string, error) {
	q, err := queries(ctx)
	if err != nil {
		return nil, err
	}
	a := uuidOf(association)
	var ids []pgtype.UUID
	// Until nothing new shows up: a version uploaded while the lock waited is locked in the next round.
	for {
		tree, err := q.ListDocumentTree(ctx, sqlcgen.ListDocumentTreeParams{AssociationID: a, ID: uuidOf(id)})
		if err != nil {
			return nil, err
		}
		if len(tree) == 0 {
			return nil, domain.ErrDocumentNotFound
		}
		if slices.Equal(tree, ids) {
			break
		}
		ids = tree
		if err := q.LockDocuments(ctx, sqlcgen.LockDocumentsParams{AssociationID: a, Ids: ids}); err != nil {
			return nil, err
		}
	}

	inUse := &domain.DomainError{Code: domain.CodeDocumentInUse}
	states, err := q.LockProtocolsOfDocumentCases(ctx, sqlcgen.LockProtocolsOfDocumentCasesParams{AssociationID: a, Ids: ids})
	if err != nil {
		return nil, err
	}
	if slices.ContainsFunc(states, func(s string) bool { return s != string(domain.ProtocolDraft) }) {
		return nil, inUse
	}
	referencedByRow, err := q.DocumentsReferenced(ctx, sqlcgen.DocumentsReferencedParams{AssociationID: a, Ids: ids})
	if err != nil {
		return nil, err
	}
	if referencedByRow {
		return nil, inUse
	}
	if linked, err := linkedElsewhere(ctx, d.Linked, association, ids); err != nil {
		return nil, err
	} else if linked {
		return nil, inUse
	}
	if err := forget(ctx, idsOf(ids)); err != nil {
		return nil, err
	}
	if err := q.DeleteCardsOfDocuments(ctx, sqlcgen.DeleteCardsOfDocumentsParams{AssociationID: a, Ids: ids}); err != nil {
		return nil, err
	}
	if err := q.DeleteReadingPartsOfDocuments(ctx, sqlcgen.DeleteReadingPartsOfDocumentsParams{AssociationID: a, Ids: ids}); err != nil {
		return nil, err
	}
	if err := q.DeleteReadingsOfDocuments(ctx, sqlcgen.DeleteReadingsOfDocumentsParams{AssociationID: a, Ids: ids}); err != nil {
		return nil, err
	}
	files, err := q.DeleteDocumentVersions(ctx, sqlcgen.DeleteDocumentVersionsParams{AssociationID: a, Ids: ids})
	if err != nil {
		return nil, referenced(err, inUse)
	}
	stored, err := q.DeleteFiles(ctx, sqlcgen.DeleteFilesParams{AssociationID: a, Ids: files})
	return stored, referenced(err, inUse)
}

func (Documents) Reading(ctx context.Context, association, document uuid.UUID, id *uuid.UUID) (ports.DocumentReading, bool, error) {
	q, err := queries(ctx)
	if err != nil {
		return ports.DocumentReading{}, false, err
	}
	arg := sqlcgen.GetSucceededReadingParams{AssociationID: uuidOf(association), DocumentID: uuidOf(document)}
	if id != nil {
		arg.ID = uuidOf(*id)
	}
	r, err := q.GetSucceededReading(ctx, arg)
	if errors.Is(err, pgx.ErrNoRows) {
		return ports.DocumentReading{}, false, nil
	}
	if err != nil {
		return ports.DocumentReading{}, false, err
	}
	rows, err := q.ListReadingParts(ctx, sqlcgen.ListReadingPartsParams{AssociationID: uuidOf(association), ReadingID: r.ID})
	if err != nil {
		return ports.DocumentReading{}, false, err
	}
	var parts []domain.ReadingPart
	for _, p := range rows {
		parts = append(parts, domain.ReadingPart{
			FirstPage: int(p.FirstPage), LastPage: int(p.LastPage),
			ReadingProposal: domain.ReadingProposal{
				Kind: textPtr(p.Kind), Number: textPtr(p.Number), DocumentDate: datePtr(p.DocumentDate),
				Counterparty: textPtr(p.Counterparty), CounterpartyCode: textPtr(p.CounterpartyCode), Subject: textPtr(p.Subject), DueText: textPtr(p.DueText),
				NetKopiyky: int8Ptr(p.NetKopiyky), VATKopiyky: int8Ptr(p.VatKopiyky), TotalKopiyky: int8Ptr(p.TotalKopiyky),
				AmountsIssue: textPtr(p.AmountsIssue),
			},
		})
	}
	var pageCount *int
	if r.PageCount.Valid {
		n := int(r.PageCount.Int32)
		pageCount = &n
	}
	return ports.DocumentReading{
		ID: uuid.UUID(r.ID.Bytes), Unsaved: r.Unsaved, FinishedAt: r.FinishedAt.Time, Parts: parts, PageCount: pageCount,
		ReadingProposal: domain.ReadingProposal{
			Kind: textPtr(r.Kind), Number: textPtr(r.Number), DocumentDate: datePtr(r.DocumentDate),
			Counterparty: textPtr(r.Counterparty), CounterpartyCode: textPtr(r.CounterpartyCode), Subject: textPtr(r.Subject), DueText: textPtr(r.DueText),
			NetKopiyky: int8Ptr(r.NetKopiyky), VATKopiyky: int8Ptr(r.VatKopiyky), TotalKopiyky: int8Ptr(r.TotalKopiyky),
			AmountsIssue: textPtr(r.AmountsIssue),
		},
	}, true, nil
}

func (Documents) ReadingRunning(ctx context.Context, association, document uuid.UUID) (bool, error) {
	q, err := queries(ctx)
	if err != nil {
		return false, err
	}
	return q.ReadingRunning(ctx, sqlcgen.ReadingRunningParams{AssociationID: uuidOf(association), DocumentID: uuidOf(document)})
}

func (Documents) LockAndCountReadings(ctx context.Context, association uuid.UUID) (int, error) {
	q, err := queries(ctx)
	if err != nil {
		return 0, err
	}
	if err := q.LockReadingCount(ctx, uuidOf(association)); err != nil {
		return 0, err
	}
	n, err := q.CountReadingsOfTheDay(ctx, uuidOf(association))
	return int(n), err
}

func (Documents) StartReading(ctx context.Context, association uuid.UUID, r ports.NewReading) error {
	q, err := queries(ctx)
	if err != nil {
		return err
	}
	return q.InsertReading(ctx, sqlcgen.InsertReadingParams{
		ID: uuidOf(r.ID), AssociationID: uuidOf(association), DocumentID: uuidOf(r.DocumentID), Model: r.Model,
		CreatedByMemberID: uuidOf(r.ByMemberID),
	})
}

func (Documents) FinishReading(ctx context.Context, association, id uuid.UUID, o ports.ReadingOutcome) (bool, error) {
	q, err := queries(ctx)
	if err != nil {
		return false, err
	}
	p, state := o.Proposal, "succeeded"
	var errorClass pgtype.Text
	if o.ErrorClass != "" {
		state, errorClass = "failed", pgtype.Text{String: string(o.ErrorClass), Valid: true}
	}
	n, err := q.FinishReading(ctx, sqlcgen.FinishReadingParams{
		AssociationID: uuidOf(association), ID: uuidOf(id), State: state, ErrorClass: errorClass,
		Kind: textOf(p.Kind), Number: textOf(p.Number), DocumentDate: optDateOf(p.DocumentDate),
		Counterparty: textOf(p.Counterparty), CounterpartyCode: textOf(p.CounterpartyCode), Subject: textOf(p.Subject), DueText: textOf(p.DueText),
		NetKopiyky: int8Of(p.NetKopiyky), VatKopiyky: int8Of(p.VATKopiyky), TotalKopiyky: int8Of(p.TotalKopiyky),
		AmountsIssue: textOf(p.AmountsIssue),
		InputTokens:  pgtype.Int4{Int32: o.InputTokens, Valid: true},
		OutputTokens: pgtype.Int4{Int32: o.OutputTokens, Valid: true},
		DurationMs:   pgtype.Int4{Int32: int32(o.Duration.Milliseconds()), Valid: true}, // under a minute
		PageCount:    pgtype.Int4{Int32: int32(o.PageCount), Valid: o.PageCount > 0},    //nolint:gosec // bounded by the cutter's object limit
	})
	if err != nil || n != 1 {
		return false, err
	}
	for i, part := range o.Parts {
		partID, err := uuid.NewV7()
		if err != nil {
			return false, err
		}
		err = q.InsertReadingPart(ctx, sqlcgen.InsertReadingPartParams{
			ID: uuidOf(partID), AssociationID: uuidOf(association), ReadingID: uuidOf(id),
			// At most domain.MaxDocumentsInFile parts, and domain.PlaceParts keeps the pages within int32.
			Position: int32(i + 1), FirstPage: int32(part.FirstPage), LastPage: int32(part.LastPage), //nolint:gosec
			Kind: textOf(part.Kind), Number: textOf(part.Number), DocumentDate: optDateOf(part.DocumentDate),
			Counterparty: textOf(part.Counterparty), CounterpartyCode: textOf(part.CounterpartyCode), Subject: textOf(part.Subject), DueText: textOf(part.DueText),
			NetKopiyky: int8Of(part.NetKopiyky), VatKopiyky: int8Of(part.VATKopiyky), TotalKopiyky: int8Of(part.TotalKopiyky),
			AmountsIssue: textOf(part.AmountsIssue),
		})
		if err != nil {
			return false, err
		}
	}
	return true, nil
}

func uuidsOf(ids []uuid.UUID) []pgtype.UUID {
	out := make([]pgtype.UUID, len(ids))
	for i, id := range ids {
		out[i] = uuidOf(id)
	}
	return out
}

func idsOf(ids []pgtype.UUID) []uuid.UUID {
	out := make([]uuid.UUID, len(ids))
	for i, id := range ids {
		out[i] = id.Bytes
	}
	return out
}

func libraryDocumentOf(r sqlcgen.ListLibraryDocumentsRow) ports.LibraryDocument {
	amount := func(v pgtype.Int8, by pgtype.UUID, at pgtype.Timestamptz) domain.Amount {
		return domain.Amount{Kopiyky: int8Ptr(v), ConfirmedBy: chairPtr(by), ConfirmedAt: timestamptzPtr(at)}
	}
	card := domain.DocumentCard{State: domain.AmountsNoCard, DocumentDate: datePtr(r.DocumentDate)}
	if r.Revision.Valid {
		card = domain.DocumentCard{
			Revision: int(r.Revision.Int32), Kind: textPtr(r.Kind), Number: textPtr(r.Number),
			Counterparty: textPtr(r.Counterparty), CounterpartyCode: textPtr(r.CounterpartyCode), Subject: textPtr(r.Subject), DueText: textPtr(r.DueText),
			Description: textPtr(r.Description), DocumentDate: datePtr(r.CardDate),
			Net:   amount(r.NetKopiyky, r.NetConfirmedByMemberID, r.NetConfirmedAt),
			VAT:   amount(r.VatKopiyky, r.VatConfirmedByMemberID, r.VatConfirmedAt),
			Total: amount(r.TotalKopiyky, r.TotalConfirmedByMemberID, r.TotalConfirmedAt),
			State: domain.AmountsState(r.AmountsState.String), ReadingID: chairPtr(r.ReadingID),
		}
	}
	return ports.LibraryDocument{
		ID: uuid.UUID(r.ID.Bytes), CaseID: optUUIDPtr(r.CaseID), DocumentDate: datePtr(r.DocumentDate),
		File: ports.StoredDocumentFile{
			ID: uuid.UUID(r.FileID.Bytes), Name: r.OriginalName, MediaType: r.MediaType, Size: r.SizeBytes,
			SHA256: hex.EncodeToString(r.Sha256), UploadedByMemberID: optUUIDPtr(r.UploadedByMemberID),
			CreatedAt: r.FileCreatedAt.Time,
		},
		Card: card, CreatedByMemberID: uuid.UUID(r.CreatedByMemberID.Bytes), CreatedAt: r.CreatedAt.Time,
	}
}

func (Documents) StartComposition(ctx context.Context, association uuid.UUID, c ports.NewComposition) error {
	q, err := queries(ctx)
	if err != nil {
		return err
	}
	return q.InsertSampleComposition(ctx, sqlcgen.InsertSampleCompositionParams{
		ID: uuidOf(c.ID), AssociationID: uuidOf(association), Model: c.Model, CreatedByMemberID: uuidOf(c.ByMemberID),
	})
}

func (Documents) FinishComposition(ctx context.Context, association, id uuid.UUID, o ports.CompositionOutcome) error {
	q, err := queries(ctx)
	if err != nil {
		return err
	}
	state := "succeeded"
	var errorClass pgtype.Text
	if o.ErrorClass != "" {
		state, errorClass = "failed", pgtype.Text{String: string(o.ErrorClass), Valid: true}
	}
	_, err = q.FinishSampleComposition(ctx, sqlcgen.FinishSampleCompositionParams{
		AssociationID: uuidOf(association), ID: uuidOf(id), State: state, ErrorClass: errorClass,
		InputTokens:  pgtype.Int4{Int32: o.InputTokens, Valid: true},
		OutputTokens: pgtype.Int4{Int32: o.OutputTokens, Valid: true},
		DurationMs:   pgtype.Int4{Int32: int32(o.Duration.Milliseconds()), Valid: true}, // under a minute
	})
	return err
}
