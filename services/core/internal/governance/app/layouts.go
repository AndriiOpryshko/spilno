package app

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/domain"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/ports"
)

// LayoutService keeps the layouts of an association and picks one for a чернетка (AC-127 to AC-129); every call
// runs on the transaction in ctx.
type LayoutService struct {
	drafts  *DraftService
	repo    ports.LayoutRepository
	roster  ports.RosterWriter
	history *HistoryService
	// originals are the files the layouts were made from.
	originals *Originals
	now       func() time.Time
}

func NewLayoutService(drafts *DraftService, repo ports.LayoutRepository, roster ports.RosterWriter, history *HistoryService,
	originals *Originals,
) *LayoutService {
	return &LayoutService{drafts: drafts, repo: repo, roster: roster, history: history, originals: originals, now: time.Now}
}

// List returns every layout, oldest first.
func (s *LayoutService) List(ctx context.Context, association uuid.UUID) ([]ports.Layout, error) {
	all, err := s.repo.List(ctx, association)
	if err != nil {
		return nil, err
	}
	originals, err := s.originals.repo.Originals(ctx, association, domain.SectionLayout)
	if err != nil {
		return nil, err
	}
	for i := range all {
		if f, ok := originals[all[i].ID]; ok {
			all[i].Example = &f
		}
	}
	return all, nil
}

// Create adds a layout. Broken fields and rules are a *domain.CodedFieldsError, one over the limit
// *domain.DomainError{Code: layout_limit_reached}, typed facts nobody confirmed a *domain.CodedFieldsError
// governance.sample_facts_unconfirmed.
func (s *LayoutService) Create(ctx context.Context, association uuid.UUID, in domain.ProtocolLayout, factsConfirmed bool) (ports.Layout, error) {
	l, err := s.checked(ctx, association, in)
	if err != nil {
		return ports.Layout{}, err
	}
	if !factsConfirmed {
		if err := confirmFacts(l.Body); err != nil {
			return ports.Layout{}, err
		}
	}
	if err := s.repo.Lock(ctx, association); err != nil {
		return ports.Layout{}, err
	}
	n, err := s.repo.Count(ctx, association)
	if err != nil {
		return ports.Layout{}, err
	}
	if n >= domain.MaxProtocolLayouts {
		return ports.Layout{}, &domain.DomainError{Code: domain.CodeLayoutLimitReached}
	}
	l.ID, l.Revision = newID(), 1
	if l.IsDefault {
		if err := s.displaceDefault(ctx, association, l); err != nil {
			return ports.Layout{}, err
		}
	}
	if err := s.repo.Insert(ctx, association, l); err != nil {
		return ports.Layout{}, err
	}
	if err := s.record(ctx, association, domain.ActionCreated, l.Name, nil, layoutValues(l)); err != nil {
		return ports.Layout{}, err
	}
	return ports.Layout{ProtocolLayout: l}, nil
}

// Save changes the layout the person saw at revision; a save that changes nothing writes nothing. An unknown id is
// domain.ErrLayoutNotFound, a stale revision *domain.DomainError{Code: layout_conflict}. Typed facts are asked
// about only when the body changes. removeOriginal stops keeping the original. It runs its own transaction: the
// storage is called after the commit.
func (s *LayoutService) Save(ctx context.Context, association, id uuid.UUID, revision int, in domain.ProtocolLayout,
	factsConfirmed, removeOriginal bool,
) (out ports.Layout, err error) {
	err = s.originals.after(ctx, association, func(ctx context.Context) (released []string, err error) {
		out, released, err = s.save(ctx, association, id, revision, in, factsConfirmed, removeOriginal)
		return released, err
	})
	return out, err
}

func (s *LayoutService) save(ctx context.Context, association, id uuid.UUID, revision int, in domain.ProtocolLayout,
	factsConfirmed, removeOriginal bool,
) (ports.Layout, []string, error) {
	none := ports.Layout{}
	l, err := s.checked(ctx, association, in)
	if err != nil {
		return none, nil, err
	}
	if err := s.repo.Lock(ctx, association); err != nil {
		return none, nil, err
	}
	old, err := s.current(ctx, association, id, revision)
	if err != nil {
		return none, nil, err
	}
	var had *ports.StoredDocumentFile
	if removeOriginal {
		if _, _, err := s.originals.repo.Hold(ctx, association, domain.SectionLayout, id); err != nil {
			return none, nil, err
		}
		originals, err := s.originals.repo.Originals(ctx, association, domain.SectionLayout)
		if err != nil {
			return none, nil, err
		}
		if f, ok := originals[id]; ok {
			had = &f
		}
	}
	l.ID, l.Revision = id, revision
	if !factsConfirmed && l.Body != old.Body {
		if err := confirmFacts(l.Body); err != nil {
			return none, nil, err
		}
	}
	if l.Name == old.Name && l.Body == old.Body && l.IsDefault == old.IsDefault && had == nil {
		out, err := s.listed(ctx, association, id)
		return out, nil, err
	}
	if l.IsDefault && !old.IsDefault {
		if err := s.displaceDefault(ctx, association, l); err != nil {
			return none, nil, err
		}
	}
	ok, err := s.repo.Update(ctx, association, l)
	if err != nil {
		return none, nil, err
	}
	if !ok {
		return none, nil, &domain.DomainError{Code: domain.CodeLayoutConflict}
	}
	before := layoutValues(old)
	var released []string
	if had != nil {
		name, gone, err := s.originals.drop(ctx, association, domain.SectionLayout, id)
		if err != nil {
			return none, nil, err
		}
		before["example_file"], released = name, gone
	}
	if err := s.record(ctx, association, domain.ActionChanged, l.Name, before, layoutValues(l)); err != nil {
		return none, nil, err
	}
	out, err := s.listed(ctx, association, id)
	return out, released, err
}

// Delete removes the layout the person saw at revision; the чернетки that picked it follow the default again. The
// refusals are those of Save, and so is the transaction.
func (s *LayoutService) Delete(ctx context.Context, association, id uuid.UUID, revision int) error {
	return s.originals.after(ctx, association, func(ctx context.Context) ([]string, error) {
		if _, err := currentMember(ctx, s.roster, association, s.now()); err != nil {
			return nil, err
		}
		if err := s.repo.Lock(ctx, association); err != nil {
			return nil, err
		}
		old, err := s.current(ctx, association, id, revision)
		if err != nil {
			return nil, err
		}
		if _, _, err := s.originals.repo.Hold(ctx, association, domain.SectionLayout, id); err != nil {
			return nil, err
		}
		name, released, err := s.originals.drop(ctx, association, domain.SectionLayout, id)
		if err != nil {
			return nil, err
		}
		ok, err := s.repo.Delete(ctx, association, id, revision)
		if err != nil {
			return nil, err
		}
		if !ok {
			return nil, &domain.DomainError{Code: domain.CodeLayoutConflict}
		}
		before := layoutValues(old)
		before["example_file"] = name
		return released, s.record(ctx, association, domain.ActionDeleted, old.Name, before, nil)
	})
}

// SetProtocolLayout picks the layout of a чернетка, nil for the default (AC-129). A layout the association does not
// have is *domain.CodedFieldsError on /layout_id.
func (s *LayoutService) SetProtocolLayout(ctx context.Context, association, protocolID uuid.UUID, layout *uuid.UUID, revision int,
) (ProtocolView, error) {
	d := s.drafts
	rec, err := d.record(ctx, association, protocolID)
	if err != nil {
		return ProtocolView{}, err
	}
	return d.change(ctx, association, &rec, revision, func(draftChange) error {
		if layout != nil {
			ok, err := s.repo.Hold(ctx, association, *layout)
			if err != nil {
				return err
			}
			if !ok {
				return &domain.CodedFieldsError{Fields: []domain.FieldIssue{
					{Pointer: "/layout_id", Detail: "is not a layout of this association"},
				}}
			}
		}
		if equalIDs(rec.LayoutID, layout) {
			return errUnchanged
		}
		return nil
	}, func() error { return d.protocols.SetLayout(ctx, association, protocolID, layout) })
}

func equalIDs(a, b *uuid.UUID) bool { return a == b || a != nil && b != nil && *a == *b }

// checked is in, cleaned and authored by the signed-in member.
func (s *LayoutService) checked(ctx context.Context, association uuid.UUID, in domain.ProtocolLayout) (domain.ProtocolLayout, error) {
	by, err := currentMember(ctx, s.roster, association, s.now())
	if err != nil {
		return in, err
	}
	l, err := in.Clean()
	if err != nil {
		return l, err
	}
	l.ChangedByMemberID = by
	return l, nil
}

// current is the stored layout, still at revision.
func (s *LayoutService) current(ctx context.Context, association, id uuid.UUID, revision int) (domain.ProtocolLayout, error) {
	l, ok, err := s.repo.Get(ctx, association, id)
	switch {
	case err != nil:
		return l, err
	case !ok:
		return l, domain.ErrLayoutNotFound
	case l.Revision != revision:
		return l, &domain.DomainError{Code: domain.CodeLayoutConflict}
	}
	return l, nil
}

// displaceDefault takes the default from whoever has it, for l to have it, and records that.
func (s *LayoutService) displaceDefault(ctx context.Context, association uuid.UUID, l domain.ProtocolLayout) error {
	was, ok, err := s.repo.Default(ctx, association)
	if err != nil || !ok {
		return err
	}
	if err := s.repo.UnsetDefault(ctx, association, l.ChangedByMemberID); err != nil {
		return err
	}
	return s.record(ctx, association, domain.ActionChanged, was.Name,
		map[string]any{"layout_default": true}, map[string]any{"layout_default": false})
}

func (s *LayoutService) listed(ctx context.Context, association, id uuid.UUID) (ports.Layout, error) {
	all, err := s.List(ctx, association)
	if err != nil {
		return ports.Layout{}, err
	}
	for _, l := range all {
		if l.ID == id {
			return l, nil
		}
	}
	return ports.Layout{}, domain.ErrLayoutNotFound
}

func (s *LayoutService) record(ctx context.Context, association uuid.UUID, action, name string, before, after map[string]any) error {
	return s.history.Record(ctx, association, domain.SectionLayout, action, name, before, after)
}

func layoutValues(l domain.ProtocolLayout) map[string]any {
	return map[string]any{"layout_name": l.Name, "layout_body": l.Body, "layout_default": l.IsDefault}
}

// confirmFacts refuses a layout with facts or names typed as text until the person has seen them (AC-123). body is a
// valid layout.
func confirmFacts(body string) error {
	parsed, err := domain.ParseLayout(body)
	if err != nil {
		return err
	}
	var fields []domain.FieldIssue
	for _, words := range parsed.TypedFacts() {
		fields = append(fields, domain.FieldIssue{Pointer: "/body", Detail: words})
	}
	if len(fields) == 0 {
		return nil
	}
	return &domain.CodedFieldsError{Code: domain.CodeSampleFactsUnconfirmed, Fields: fields}
}
