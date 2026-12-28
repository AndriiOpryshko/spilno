package app

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/domain"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/ports"
)

type getDocument struct {
	ports.DocumentRepository
	found bool
	err   error
}

func (r getDocument) Get(context.Context, uuid.UUID, uuid.UUID) (ports.LibraryDocument, bool, error) {
	return ports.LibraryDocument{}, r.found, r.err
}

type findFile struct {
	ports.FileCatalog
	err error
}

func (r findFile) Find(context.Context, uuid.UUID, uuid.UUID) (ports.FileRecord, error) {
	return ports.FileRecord{}, r.err
}

// «A document was deleted» is said only when it was: a failure of the database stays itself.
func TestProposalDocumentErrors(t *testing.T) {
	down := errors.New("database down")
	for name, tc := range map[string]struct {
		documents getDocument
		catalog   findFile
		want      error
		missing   bool
	}{
		"the read fails":      {getDocument{err: down}, findFile{}, down, false},
		"no document":         {getDocument{}, findFile{}, domain.ErrDocumentNotFound, true},
		"its file gone too":   {getDocument{found: true}, findFile{err: ports.ErrFileNotFound}, domain.ErrDocumentNotFound, true},
		"the file read fails": {getDocument{found: true}, findFile{err: down}, down, false},
		"both there":          {getDocument{found: true}, findFile{}, nil, false},
	} {
		s := &ProposalService{drafts: &DraftService{documents: tc.documents}, catalog: tc.catalog}
		_, _, err := s.withFile(context.Background(), uuid.Nil, uuid.Nil)
		if !errors.Is(err, tc.want) || errors.Is(err, domain.ErrDocumentNotFound) != tc.missing {
			t.Errorf("%s: %v", name, err)
		}
	}
}
