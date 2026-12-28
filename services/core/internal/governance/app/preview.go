package app

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/google/uuid"

	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/domain"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/ports"
)

// Preview lays out the чернетка as the PDF of the vote would, on the transaction in ctx (AC-119, AC-120): it refuses
// nothing a person has yet to fill in, marks it instead, and writes nothing. With proposals the offered ones stand in
// place of the saved texts (AC-121). Out of чернетка it is governance.transition_not_allowed.
func (s *PollService) Preview(ctx context.Context, association, protocolID uuid.UUID, proposals bool) ([]byte, error) {
	v, err := s.drafts.Get(ctx, association, protocolID)
	if err != nil {
		return nil, err
	}
	if domain.ProtocolState(v.Protocol.State) != domain.ProtocolDraft {
		return nil, errOutOfDraft()
	}
	if !proposals {
		v.Proposals = nil
	}
	items, err := s.previewItems(ctx, association, v)
	if err != nil {
		return nil, err
	}
	content, err := s.compose(ctx, association, v, items, true)
	if err != nil {
		return nil, err
	}
	pdf, err := s.printer.Print(content)
	if err != nil {
		return nil, fmt.Errorf("protocol %s: %w", protocolID, err)
	}
	return pdf, nil
}

// previewItems are the items with the offered proposals of v, several questions as several items as Apply would make
// them, and the typed facts to mark: those of the proposal, else those the proposals of the item's wordings reported.
func (s *PollService) previewItems(ctx context.Context, association uuid.UUID, v ProtocolView) ([]printItem, error) {
	var ids []uuid.UUID
	for _, it := range v.Protocol.Items {
		for _, version := range it.Versions {
			if version.ProposalID != nil && !slices.Contains(ids, *version.ProposalID) {
				ids = append(ids, *version.ProposalID)
			}
		}
	}
	taken := map[uuid.UUID][]domain.ProposedQuestion{}
	if len(ids) > 0 {
		var err error
		if taken, err = s.drafts.protocols.ProposedQuestions(ctx, association, ids); err != nil {
			return nil, err
		}
	}
	var out []printItem
	for i, it := range v.Protocol.Items {
		in := v.pdfInput.Items[i]
		// The name of an item added from a sample is the sample's, with what a person left typed in it.
		var named []string
		if it.TemplateID != nil {
			sample, _, err := s.drafts.templates.Get(ctx, association, *it.TemplateID)
			if err != nil {
				return nil, err
			}
			named = domain.TypedIn(sample.Name)
		}
		offered, ok := v.Proposals[it.ID]
		if !ok {
			out = append(out, printItem{PDFItem: in, facts: append(oldFacts(it, taken), named...)})
			continue
		}
		for n, q := range offered.Questions {
			next := printItem{PDFItem: in, facts: append(highlighted(q), named...), proposed: true}
			next.Texts = q.Texts
			// The first question is the item itself and keeps a name it has.
			if n > 0 || in.Subject == nil || strings.TrimSpace(*in.Subject) == "" {
				next.Subject, next.newName = q.Name, true
			}
			out = append(out, next)
		}
	}
	return out, nil
}

// oldFacts are the highlighted facts of every proposal a wording of the item was taken from, the earlier ones too: a
// later edit names none, and the old number may still stand.
func oldFacts(item ports.AgendaItemRecord, taken map[uuid.UUID][]domain.ProposedQuestion) []string {
	var out []string
	for _, version := range item.Versions {
		if version.ProposalID != nil {
			for _, q := range taken[*version.ProposalID] {
				out = append(out, highlighted(q)...)
			}
		}
	}
	return out
}

// highlighted are the typed facts the proposal showed as possibly old ones (AC-87).
func highlighted(q domain.ProposedQuestion) []string {
	var out []string
	for _, r := range q.Remarks {
		if (r.Kind == domain.RemarkInTemplate || r.Kind == domain.RemarkNowhere) && r.Text != nil {
			out = append(out, *r.Text)
		}
	}
	return out
}
