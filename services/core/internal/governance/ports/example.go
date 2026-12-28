package ports

import (
	"context"

	"github.com/google/uuid"
)

// ExampleText takes the text of an uploaded example, tables as «|» lines (ADR-0025). An error is a
// *domain.CodedFieldsError governance.example_invalid that holds nothing of the file.
type ExampleText interface {
	Text(data []byte) (string, error)
}

// ExampleFile is a kept original to store: its files row (AC-134).
type ExampleFile struct {
	StoredDocumentFile
	DriveFileID, DriveRevisionID string
}

// ExampleFiles stores the kept originals on the transaction in ctx; every query filters by the association. A section
// is domain.SectionTemplate or domain.SectionLayout.
type ExampleFiles interface {
	// Originals returns the original of every sample or layout that has one, by its id.
	Originals(ctx context.Context, association uuid.UUID, section string) (map[uuid.UUID]StoredDocumentFile, error)
	// Hold holds the sample or layout against every writer until the transaction ends and returns its name; false when
	// the association has none with the id.
	Hold(ctx context.Context, association uuid.UUID, section string, id uuid.UUID) (string, bool, error)
	// SetOriginal names the file as the original of the held sample or layout, nil for none.
	SetOriginal(ctx context.Context, association uuid.UUID, section string, id uuid.UUID, file *uuid.UUID) error
	Add(ctx context.Context, association uuid.UUID, f ExampleFile) error
	// Release removes the files row when nothing names it any more and returns its storage id, else "". Releases of
	// one file wait for each other, so of the last two names exactly one finds it unnamed.
	Release(ctx context.Context, association, file uuid.UUID) (string, error)
}
