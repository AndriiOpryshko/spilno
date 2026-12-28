package postgres

import (
	"context"
	"encoding/hex"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/adapters/postgres/sqlcgen"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/domain"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/ports"
)

// ExampleFiles stores the kept originals on the transaction in ctx.
type ExampleFiles struct{}

var _ ports.ExampleFiles = ExampleFiles{}

func (ExampleFiles) Originals(ctx context.Context, association uuid.UUID, section string) (map[uuid.UUID]ports.StoredDocumentFile, error) {
	q, err := queries(ctx)
	if err != nil {
		return nil, err
	}
	named := map[uuid.UUID]uuid.UUID{} // the sample or layout to its file
	if section == domain.SectionLayout {
		rows, err := q.ListLayoutExamples(ctx, uuidOf(association))
		if err != nil {
			return nil, err
		}
		for _, r := range rows {
			named[r.ID.Bytes] = r.ExampleFileID.Bytes
		}
	} else {
		rows, err := q.ListTemplateExamples(ctx, uuidOf(association))
		if err != nil {
			return nil, err
		}
		for _, r := range rows {
			named[r.ID.Bytes] = r.ExampleFileID.Bytes
		}
	}
	out := map[uuid.UUID]ports.StoredDocumentFile{}
	if len(named) == 0 {
		return out, nil
	}
	params := sqlcgen.ListExampleFilesParams{AssociationID: uuidOf(association)}
	for _, file := range named {
		params.Ids = append(params.Ids, uuidOf(file))
	}
	rows, err := q.ListExampleFiles(ctx, params)
	if err != nil {
		return nil, err
	}
	files := map[uuid.UUID]ports.StoredDocumentFile{}
	for _, r := range rows {
		f := ports.StoredDocumentFile{
			ID: r.ID.Bytes, Name: r.OriginalName, MediaType: r.MediaType, Size: r.SizeBytes,
			SHA256: hex.EncodeToString(r.Sha256), CreatedAt: r.CreatedAt.Time,
		}
		if r.UploadedByMemberID.Valid {
			f.UploadedByMemberID = new(uuid.UUID(r.UploadedByMemberID.Bytes))
		}
		files[f.ID] = f
	}
	for owner, file := range named {
		if f, ok := files[file]; ok {
			out[owner] = f
		}
	}
	return out, nil
}

func (ExampleFiles) Hold(ctx context.Context, association uuid.UUID, section string, id uuid.UUID) (string, bool, error) {
	q, err := queries(ctx)
	if err != nil {
		return "", false, err
	}
	var name string
	if section == domain.SectionLayout {
		name, err = q.HoldLayoutExample(ctx, sqlcgen.HoldLayoutExampleParams{AssociationID: uuidOf(association), ID: uuidOf(id)})
	} else {
		name, err = q.HoldTemplateExample(ctx, sqlcgen.HoldTemplateExampleParams{AssociationID: uuidOf(association), ID: uuidOf(id)})
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return "", false, nil
	}
	return name, err == nil, err
}

func (ExampleFiles) SetOriginal(ctx context.Context, association uuid.UUID, section string, id uuid.UUID, file *uuid.UUID) error {
	q, err := queries(ctx)
	if err != nil {
		return err
	}
	if section == domain.SectionLayout {
		return q.SetLayoutExample(ctx, sqlcgen.SetLayoutExampleParams{AssociationID: uuidOf(association), ID: uuidOf(id), FileID: chairOf((*[16]byte)(file))})
	}
	return q.SetTemplateExample(ctx, sqlcgen.SetTemplateExampleParams{AssociationID: uuidOf(association), ID: uuidOf(id), FileID: chairOf((*[16]byte)(file))})
}

func (ExampleFiles) Add(ctx context.Context, association uuid.UUID, f ports.ExampleFile) error {
	q, err := queries(ctx)
	if err != nil {
		return err
	}
	sum, err := hex.DecodeString(f.SHA256)
	if err != nil {
		return err
	}
	return q.InsertFile(ctx, sqlcgen.InsertFileParams{
		ID: uuidOf(f.ID), AssociationID: uuidOf(association), DriveFileID: f.DriveFileID, DriveRevisionID: f.DriveRevisionID,
		Sha256: sum, SizeBytes: f.Size, MediaType: f.MediaType, OriginalName: f.Name, UploadedByMemberID: chairOf((*[16]byte)(f.UploadedByMemberID)),
	})
}

func (ExampleFiles) Release(ctx context.Context, association, file uuid.UUID) (string, error) {
	q, err := queries(ctx)
	if err != nil {
		return "", err
	}
	_, err = q.LockExampleFile(ctx, sqlcgen.LockExampleFileParams{AssociationID: uuidOf(association), ID: uuidOf(file)})
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil // released by another
	}
	if err != nil {
		return "", err
	}
	named, err := q.ExampleFileNamed(ctx, sqlcgen.ExampleFileNamedParams{AssociationID: uuidOf(association), ID: uuidOf(file)})
	if err != nil || named {
		return "", err
	}
	stored, err := q.DeleteFiles(ctx, sqlcgen.DeleteFilesParams{AssociationID: uuidOf(association), Ids: []pgtype.UUID{uuidOf(file)}})
	if err != nil || len(stored) == 0 {
		return "", err
	}
	return stored[0], nil
}
