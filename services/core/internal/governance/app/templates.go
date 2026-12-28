package app

import (
	"context"
	"slices"
	"time"

	"github.com/google/uuid"

	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/domain"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/ports"
)

// TemplateService keeps the decision templates of an association (AC-90); every call runs on the
// transaction in ctx.
type TemplateService struct {
	repo      ports.TemplateRepository
	documents ports.DocumentRepository
	roster    ports.RosterWriter
	history   *HistoryService
	originals *Originals
	now       func() time.Time
}

func NewTemplateService(repo ports.TemplateRepository, documents ports.DocumentRepository, roster ports.RosterWriter,
	history *HistoryService, originals *Originals,
) *TemplateService {
	return &TemplateService{repo: repo, documents: documents, roster: roster, history: history, originals: originals, now: time.Now}
}

// Template is a decision template with its basis document in the newest version and the original it was made from.
type Template struct {
	domain.DecisionTemplate
	Basis   *ports.LibraryDocument
	Example *ports.StoredDocumentFile
}

// List returns every template, oldest first.
func (s *TemplateService) List(ctx context.Context, association uuid.UUID) ([]Template, error) {
	templates, err := s.repo.List(ctx, association)
	if err != nil {
		return nil, err
	}
	return s.withBasis(ctx, association, templates...)
}

// Create adds a template. Broken fields are a *domain.CodedFieldsError, one over the limit
// *domain.DomainError{Code: template_limit_reached}, typed facts nobody confirmed a *domain.CodedFieldsError
// governance.sample_facts_unconfirmed.
func (s *TemplateService) Create(ctx context.Context, association uuid.UUID, in domain.DecisionTemplate, factsConfirmed bool) (Template, error) {
	t, err := s.checked(ctx, association, in)
	if err != nil {
		return Template{}, err
	}
	if !factsConfirmed {
		if err := confirmSampleFacts(t); err != nil {
			return Template{}, err
		}
	}
	n, err := s.repo.LockAndCount(ctx, association)
	if err != nil {
		return Template{}, err
	}
	if n >= domain.MaxDecisionTemplates {
		return Template{}, &domain.DomainError{Code: domain.CodeTemplateLimitReached}
	}
	t.ID, t.Revision = newID(), 1
	if err := s.repo.Insert(ctx, association, t); err != nil {
		return Template{}, err
	}
	if err := s.record(ctx, association, domain.ActionCreated, t.Name, nil, templateValues(t)); err != nil {
		return Template{}, err
	}
	return s.one(ctx, association, t)
}

// Save changes the template the person saw at revision. An unknown id is domain.ErrTemplateNotFound, a stale
// revision *domain.DomainError{Code: template_conflict}. Typed facts are asked about only when the name, the note or
// a text changes. removeOriginal stops keeping the original. It runs its own transaction: the storage is called after
// the commit.
func (s *TemplateService) Save(ctx context.Context, association, id uuid.UUID, revision int, in domain.DecisionTemplate,
	factsConfirmed, removeOriginal bool,
) (out Template, err error) {
	err = s.originals.after(ctx, association, func(ctx context.Context) (released []string, err error) {
		out, released, err = s.save(ctx, association, id, revision, in, factsConfirmed, removeOriginal)
		return released, err
	})
	return out, err
}

func (s *TemplateService) save(ctx context.Context, association, id uuid.UUID, revision int, in domain.DecisionTemplate,
	factsConfirmed, removeOriginal bool,
) (Template, []string, error) {
	t, err := s.checked(ctx, association, in)
	if err != nil {
		return Template{}, nil, err
	}
	t.ID, t.Revision = id, revision
	// Read before the revision-guarded write: a successful one changed exactly this.
	old, found, err := s.repo.Get(ctx, association, id)
	if err != nil {
		return Template{}, nil, err
	}
	// A deleted or changed template is refused below, whatever the new texts hold.
	if !factsConfirmed && found && old.Revision == revision &&
		[5]string{t.Name, t.Context, t.Report, t.Motion, t.Decision} != [5]string{old.Name, old.Context, old.Report, old.Motion, old.Decision} {
		if err := confirmSampleFacts(t); err != nil {
			return Template{}, nil, err
		}
	}
	ok, err := s.repo.Update(ctx, association, t)
	if err != nil {
		return Template{}, nil, err
	}
	if !ok {
		return Template{}, nil, s.lost(ctx, association, id)
	}
	before := templateValues(old)
	// The API answers a basis in its newest version and the form sends that id back: for the history, a later version
	// of the same document is no change.
	if old.BasisDocumentID != nil && t.BasisDocumentID != nil && *old.BasisDocumentID != *t.BasisDocumentID {
		versions, err := s.documents.Versions(ctx, association, *t.BasisDocumentID)
		if err != nil {
			return Template{}, nil, err
		}
		if slices.ContainsFunc(versions, func(v ports.DocumentVersion) bool { return v.ID == *old.BasisDocumentID }) {
			before["basis_document"] = t.BasisDocumentID
		}
	}
	var released []string
	if removeOriginal {
		// The update holds the row, so no other keep can name a file in between.
		name, gone, err := s.originals.drop(ctx, association, domain.SectionTemplate, id)
		if err != nil {
			return Template{}, nil, err
		}
		before["example_file"], released = name, gone
	}
	if err := s.record(ctx, association, domain.ActionChanged, t.Name, before, templateValues(t)); err != nil {
		return Template{}, nil, err
	}
	t.Revision++
	out, err := s.one(ctx, association, t)
	return out, released, err
}

// Delete removes the template the person saw at revision; the refusals are those of Save, and so is the transaction.
func (s *TemplateService) Delete(ctx context.Context, association, id uuid.UUID, revision int) error {
	return s.originals.after(ctx, association, func(ctx context.Context) ([]string, error) {
		if _, err := currentMember(ctx, s.roster, association, s.now()); err != nil {
			return nil, err
		}
		// Held first, so that no original is named between reading it and the deletion.
		if _, _, err := s.originals.repo.Hold(ctx, association, domain.SectionTemplate, id); err != nil {
			return nil, err
		}
		old, _, err := s.repo.Get(ctx, association, id)
		if err != nil {
			return nil, err
		}
		name, released, err := s.originals.drop(ctx, association, domain.SectionTemplate, id)
		if err != nil {
			return nil, err
		}
		ok, err := s.repo.Delete(ctx, association, id, revision)
		if err != nil {
			return nil, err
		}
		if !ok {
			return nil, s.lost(ctx, association, id) // rolls the drop back
		}
		before := templateValues(old)
		before["example_file"] = name
		return released, s.record(ctx, association, domain.ActionDeleted, old.Name, before, nil)
	})
}

func (s *TemplateService) record(ctx context.Context, association uuid.UUID, action, name string, before, after map[string]any) error {
	return s.history.Record(ctx, association, domain.SectionTemplate, action, name, before, after)
}

func templateValues(t domain.DecisionTemplate) map[string]any {
	return map[string]any{
		"template_name": t.Name, "template_context": given(t.Context), "template_report": given(t.Report),
		"template_motion": given(t.Motion), "template_decision": given(t.Decision), "share_part": t.SharePart,
		"share_whole": t.ShareWhole, "basis_document": t.BasisDocumentID,
	}
}

// given is nil for an empty text, so that the history says «not given».
func given(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// confirmSampleFacts refuses a sample with facts or names typed as text until the person has seen them (AC-123).
func confirmSampleFacts(t domain.DecisionTemplate) error {
	fields := t.TypedFacts()
	if len(fields) == 0 {
		return nil
	}
	return &domain.CodedFieldsError{Code: domain.CodeSampleFactsUnconfirmed, Fields: fields}
}

// lost says why a guarded write changed nothing: deleted meanwhile, or changed.
func (s *TemplateService) lost(ctx context.Context, association, id uuid.UUID) error {
	_, ok, err := s.repo.Get(ctx, association, id)
	switch {
	case err != nil:
		return err
	case !ok:
		return domain.ErrTemplateNotFound
	}
	return &domain.DomainError{Code: domain.CodeTemplateConflict}
}

// checked is in, cleaned and authored by the signed-in member, with every broken field named at once. It holds
// the basis document's row until the transaction ends, so a deletion at the same moment cannot win.
func (s *TemplateService) checked(ctx context.Context, association uuid.UUID, in domain.DecisionTemplate) (domain.DecisionTemplate, error) {
	by, err := currentMember(ctx, s.roster, association, s.now())
	if err != nil {
		return in, err
	}
	t, issues := in.Clean()
	if t.BasisDocumentID != nil && t.SharePart != nil && t.ShareWhole != nil {
		ok, err := s.documents.Lock(ctx, association, *t.BasisDocumentID)
		if err != nil {
			return t, err
		}
		if !ok {
			issues = append(issues, domain.FieldIssue{Pointer: "/basis_document_id", Detail: "is not a document of this association"})
		}
	}
	if len(issues) > 0 {
		return t, &domain.CodedFieldsError{Fields: issues}
	}
	t.ChangedByMemberID = by
	return t, nil
}

func (s *TemplateService) one(ctx context.Context, association uuid.UUID, t domain.DecisionTemplate) (Template, error) {
	out, err := s.withBasis(ctx, association, t)
	if err != nil {
		return Template{}, err
	}
	return out[0], nil
}

// withBasis reads each basis document in its newest version, as an item's documents are read (at most 20 here).
func (s *TemplateService) withBasis(ctx context.Context, association uuid.UUID, templates ...domain.DecisionTemplate) ([]Template, error) {
	out := make([]Template, len(templates))
	originals, err := s.originals.repo.Originals(ctx, association, domain.SectionTemplate)
	if err != nil {
		return nil, err
	}
	var newest []uuid.UUID
	for i, t := range templates {
		out[i] = Template{DecisionTemplate: t}
		if f, ok := originals[t.ID]; ok {
			out[i].Example = &f
		}
		if t.BasisDocumentID == nil {
			continue
		}
		versions, err := s.documents.Versions(ctx, association, *t.BasisDocumentID)
		if err != nil {
			return nil, err
		}
		if len(versions) == 0 {
			continue // deleted together with the template's last hold on it, between the two reads
		}
		// Oldest first.
		d, ok, err := s.documents.Get(ctx, association, versions[len(versions)-1].ID)
		if err != nil {
			return nil, err
		}
		if ok {
			out[i].Basis, newest = &d, append(newest, d.ID)
		}
	}
	if len(newest) == 0 {
		return out, nil
	}
	uses, err := s.documents.Uses(ctx, association, newest)
	if err != nil {
		return nil, err
	}
	for _, t := range out {
		if t.Basis != nil {
			t.Basis.UsedIn = uses[t.Basis.ID]
		}
	}
	return out, nil
}
