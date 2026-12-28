package app

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/domain"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/ports"
	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/db"
)

// ErrPollRoundNotFound is returned when the protocol has no poll round with the number.
var ErrPollRoundNotFound = errors.New("poll round not found")

// PollService makes a protocol's PDFs, opens the vote, takes the votes and finishes it (ADR-0024).
type PollService struct {
	drafts     *DraftService
	layouts    ports.LayoutRepository
	printer    ports.ProtocolPrinter
	files      ports.FilesResolver         // nil until the storage is wired
	requisites ports.AssociationRequisites // wired by SetRequisites
	hold       ports.StorageHold
}

func NewPollService(drafts *DraftService, printer ports.ProtocolPrinter, layouts ports.LayoutRepository) *PollService {
	return &PollService{drafts: drafts, printer: printer, layouts: layouts}
}

// SetFiles wires the storage the PDF goes to; call it before serving.
func (s *PollService) SetFiles(files ports.FilesResolver) { s.files = files }

// SetHold wires the lock on the storage connection; call it before serving.
func (s *PollService) SetHold(hold ports.StorageHold) { s.hold = hold }

// SetRequisites wires who knows the association's requisites; call it before serving.
func (s *PollService) SetRequisites(requisites ports.AssociationRequisites) {
	s.requisites = requisites
}

// Start makes the PDF of the чернетка and opens the next round on exactly its text, all or nothing (AC-102): it
// reads and checks, lays out and uploads outside any transaction, then records everything in one transaction that
// builds the content again. *domain.CodedFieldsError governance.draft_incomplete names every blocking line of
// «Перед PDF»; anything that changed between the two readings is governance.draft_revision_conflict.
func (s *PollService) Start(ctx context.Context, association, protocolID uuid.UUID, revision int) (ProtocolView, error) {
	var (
		content domain.Printed
		store   ports.Files
		account string
	)
	err := db.InScope(ctx, func(ctx context.Context) error {
		d := s.drafts
		rec, err := d.record(ctx, association, protocolID)
		if err != nil {
			return err
		}
		by, err := d.member(ctx, association)
		if err != nil {
			return err
		}
		if _, err := domain.RestoreProtocol(domain.ProtocolState(rec.State), rec.Revision, 0).
			MarkReadyForVote(revision, by.String(), d.now()); err != nil {
			return err
		}
		if content, err = s.content(ctx, association, rec); err != nil {
			return err
		}
		if account, err = holdWritable(ctx, s.hold, association); err != nil {
			return err
		}
		store, err = resolveFiles(ctx, s.files, association)
		return err
	})
	if err != nil {
		return ProtocolView{}, err
	}

	pdf, err := s.printer.Print(content)
	if err != nil {
		return ProtocolView{}, fmt.Errorf("protocol %s: %w", protocolID, err)
	}
	date, err := time.Parse(time.DateOnly, content.MeetingDate)
	if err != nil {
		return ProtocolView{}, err
	}
	name := "Проєкт протоколу від " + date.Format("02.01.2006") + ".pdf"
	// From here a client that leaves stops nothing (see pdfUploadsTimeout).
	detached := context.WithoutCancel(ctx)
	files, cancel := context.WithTimeout(detached, pdfUploadsTimeout)
	defer cancel()
	stored, err := uploadPDF(files, store, protocolID, date, name, pdf)
	if err != nil {
		return ProtocolView{}, err
	}

	round := ports.NewPollRound{
		Copy: ports.NewPrintCopy{
			ProtocolID: protocolID, Revision: revision, CopyID: newID(), FileID: newID(), Stored: stored, FileName: name,
		},
		RoundID: newID(),
	}
	rows, cancelRows := context.WithTimeout(detached, pdfRecordTimeout)
	defer cancelRows()
	out, by, err := s.open(rows, association, account, round, content)
	if err != nil {
		removeOrphan(ctx, store, stored.ID, err)
		return ProtocolView{}, err
	}
	slog.InfoContext(ctx, "protocol pdf made", "protocol_id", protocolID, "print_copy_id", round.Copy.CopyID, "member_id", by)
	return out, nil
}

// uploadPDF puts the file into the protocol's folder, named after the meeting date when it is first made.
func uploadPDF(ctx context.Context, store ports.Files, protocol uuid.UUID, date time.Time, name string, pdf []byte,
) (ports.StoredFile, error) {
	folder := []ports.Folder{
		{Key: "protocols", Name: "Протоколи"},
		{Key: protocol.String(), Name: "Протокол від " + date.Format("02.01.2006")},
	}
	stored, err := store.Upload(ctx, folder, name, "application/pdf", bytes.NewReader(pdf))
	if errors.Is(err, ports.ErrChecksumMismatch) || err != nil && ctx.Err() != nil {
		return ports.StoredFile{}, &domain.DomainError{Code: domain.CodeStorageUnavailable}
	}
	return stored, err
}

// open records the preview and the round in one transaction, when what was printed is still what the protocol says.
// The locks are taken in the order of every writer: the meeting, the documents by id, the protocol.
func (s *PollService) open(ctx context.Context, association uuid.UUID, account string, round ports.NewPollRound,
	printed domain.Printed,
) (out ProtocolView, by uuid.UUID, err error) {
	d := s.drafts
	changed := &domain.DomainError{Code: domain.CodeRevisionConflict}
	err = db.InScope(ctx, func(ctx context.Context) error {
		if err := holdSame(ctx, s.hold, association, account); err != nil {
			return err
		}
		rec, err := d.record(ctx, association, round.Copy.ProtocolID)
		if err != nil {
			return err
		}
		if by, err = d.member(ctx, association); err != nil {
			return err
		}
		if err := d.protocols.LockMeeting(ctx, association, rec.MeetingID); err != nil {
			return err
		}
		if err := s.lockDocuments(ctx, association, rec); err != nil {
			return err
		}
		if err := d.protocols.Lock(ctx, association, rec.ID, round.Copy.Revision); err != nil {
			return err
		}
		// Read again now that nothing can move: a lost race shows here.
		if rec, err = d.record(ctx, association, round.Copy.ProtocolID); err != nil {
			return err
		}
		if domain.ProtocolState(rec.State) != domain.ProtocolDraft {
			return changed
		}
		now, err := s.content(ctx, association, rec)
		var incomplete *domain.CodedFieldsError
		if errors.As(err, &incomplete) {
			return changed
		}
		if err != nil {
			return err
		}
		frozen, err := json.Marshal(printed)
		if err != nil {
			return err
		}
		again, err := json.Marshal(now)
		if err != nil {
			return err
		}
		if !bytes.Equal(frozen, again) {
			return changed
		}

		p := domain.RestoreProtocol(domain.ProtocolState(rec.State), rec.Revision, 0)
		at := d.now().UTC()
		if _, err := p.MarkReadyForVote(round.Copy.Revision, by.String(), at); err != nil {
			return err
		}
		round.Copy.ByMemberID, round.Frozen = by, frozen
		if err := d.protocols.AddPollRound(ctx, association, round); err != nil {
			return err
		}
		from := rec.State
		rec.State, rec.Items = string(p.State()), nil // no row under the protocol changes
		rec.Transitions = append(rec.Transitions, ports.TransitionRecord{
			ID: newID(), From: &from, To: rec.State, Revision: rec.Revision, ActorMemberID: &by, At: at,
		})
		if err := d.protocols.Save(ctx, association, rec, round.Copy.Revision); err != nil {
			return err
		}
		out, err = d.Get(ctx, association, rec.ID)
		return err
	})
	return out, by, err
}

// lockDocuments holds the newest version of every document the protocol rests on, in id order: a card is not saved
// and a version is not added until the transaction ends.
func (s *PollService) lockDocuments(ctx context.Context, association uuid.UUID, rec ports.ProtocolRecord) error {
	d := s.drafts
	meeting, err := d.meetings.Get(ctx, association, rec.MeetingID)
	if err != nil {
		return err
	}
	v, err := d.view(ctx, association, rec, meeting)
	if err != nil {
		return err
	}
	var ids []uuid.UUID
	for _, documents := range v.ItemDocuments {
		for _, doc := range documents {
			ids = append(ids, doc.Document.ID)
		}
	}
	slices.SortFunc(ids, func(a, b uuid.UUID) int { return strings.Compare(a.String(), b.String()) })
	for _, id := range slices.Compact(ids) {
		if _, err := d.documents.Lock(ctx, association, id); err != nil {
			return err
		}
	}
	return nil
}

// content is what the preview of the чернетка rec says now.
func (s *PollService) content(ctx context.Context, association uuid.UUID, rec ports.ProtocolRecord) (domain.Printed, error) {
	d := s.drafts
	meeting, err := d.meetings.Get(ctx, association, rec.MeetingID)
	if err != nil {
		return domain.Printed{}, err
	}
	v, err := d.view(ctx, association, rec, meeting)
	if err != nil {
		return domain.Printed{}, err
	}
	if issues := incomplete(v); len(issues) > 0 {
		return domain.Printed{}, &domain.CodedFieldsError{Code: domain.CodeDraftIncomplete, Fields: issues}
	}
	items := make([]printItem, len(rec.Items))
	for i := range rec.Items {
		items[i] = printItem{PDFItem: v.pdfInput.Items[i]}
	}
	return s.compose(ctx, association, v, items, false)
}

// printItem is one item to put on paper: the texts of it and, for the preview, what to mark in them.
type printItem struct {
	domain.PDFItem
	facts             []string // typed facts that may be old ones
	proposed, newName bool     // the texts, and the name, are of an offered proposal
}

// compose is what the чернетка of v says with the items. The vote's (preview false) refuses a missing value; the
// preview's prints «___» for it and marks what a person has to look at again.
func (s *PollService) compose(ctx context.Context, association uuid.UUID, v ProtocolView, items []printItem, preview bool,
) (domain.Printed, error) {
	d, meeting := s.drafts, v.Meeting
	settings, err := d.settings.Current(ctx, association)
	if err != nil {
		return domain.Printed{}, err
	}
	if s.requisites == nil {
		return domain.Printed{}, errors.New("the association's requisites are not wired")
	}
	out := domain.Printed{
		MeetingDate: v.MeetingDate.Format(time.DateOnly), MeetingForm: settings.Settings.MeetingForm,
		MarkLayout: preview,
		Board:      make([]domain.PrintedMember, len(v.Roster)), Items: make([]domain.PrintedItem, len(items)),
	}
	if out.Layout, err = s.layoutOf(ctx, association, v.Protocol.LayoutID); err != nil {
		return domain.Printed{}, err
	}
	if out.Association, err = s.requisites(ctx, association); err != nil {
		return domain.Printed{}, err
	}
	for i, e := range v.Roster {
		out.Board[i] = domain.PrintedMember{ID: e.ID, FullName: e.Entry.FullName}
		// «Перед PDF» has a line when the головуючий is missing or off the board.
		if c := meeting.ChairBoardMemberID; c != nil && uuid.UUID(*c) == e.ID {
			out.Chair = out.Board[i]
		}
	}
	chair := out.Chair.FullName
	if preview && chair == "" {
		out.Chair = domain.PrintedMember{FullName: domain.Unknown, Mark: domain.MarkUnsure}
	}
	for i, in := range items {
		if preview {
			out.Items[i] = in.Preview(v.MeetingDate, chair, in.facts, in.proposed, in.newName)
			continue
		}
		it := v.Protocol.Items[i]
		item := domain.PrintedItem{ID: it.ID, Subject: *in.Subject, Cards: []domain.PrintedCard{}}
		for _, t := range []struct {
			name      string
			fragments []domain.Fragment
			to        *[]domain.PrintedPiece
		}{{"report_fragments", in.Texts.Report, &item.Report}, {"motion_fragments", in.Texts.Motion, &item.Motion}, {"fragments", in.Texts.Decision, &item.Decision}} {
			var ok bool
			if *t.to, ok = in.Pieces(t.fragments, v.MeetingDate, chair); !ok {
				return domain.Printed{}, &domain.CodedFieldsError{Code: domain.CodeDraftIncomplete, Fields: []domain.FieldIssue{
					{Pointer: fmt.Sprintf("/agenda_items/%d/%s", i, t.name), Detail: string(domain.IssueValueMissing)},
				}}
			}
		}
		fragments := in.Texts.All()
		for _, doc := range v.ItemDocuments[it.ID] {
			if domain.UsesDocument(fragments, doc.ID.String()) {
				item.Cards = append(item.Cards, domain.PrintedCard{
					ItemDocumentID: doc.ID, DocumentID: doc.Document.ID, Revision: doc.Document.Card.Revision,
				})
			}
		}
		out.Items[i] = item
	}
	return out, nil
}

// incomplete are the blocking lines of «Перед PDF», each at what it is about, with its kind.
func incomplete(v ProtocolView) []domain.FieldIssue {
	var out []domain.FieldIssue
	for _, issue := range v.BeforePDF {
		if !issue.Blocking {
			continue
		}
		pointer := "/agenda_items"
		if issue.Kind == domain.IssueChairMissing {
			pointer = "/meeting/chair_board_member_id"
		}
		if issue.AgendaItemID != nil {
			i := slices.IndexFunc(v.Protocol.Items, func(it ports.AgendaItemRecord) bool { return it.ID == uuid.UUID(*issue.AgendaItemID) })
			pointer = fmt.Sprintf("/agenda_items/%d", i)
			switch {
			case issue.ItemDocumentID != nil:
				pointer += "/documents/" + uuid.UUID(*issue.ItemDocumentID).String()
			case issue.Kind == domain.IssueSubjectMissing:
				pointer += "/subject"
			default:
				pointer += "/fragments"
			}
		}
		out = append(out, domain.FieldIssue{Pointer: pointer, Detail: string(issue.Kind)})
	}
	return out
}

// Vote records the signed-in member's choice on an item in the open round and returns the protocol's items and the
// round (AC-31, AC-32, AC-05e). It runs on the transaction in ctx; the protocol is held so that it does not leave
// the vote meanwhile, and a finish waits for it. The same choice again records nothing. The count is that of the
// members who have not voted.
func (s *PollService) Vote(ctx context.Context, association, protocolID uuid.UUID, number int, itemID, memberID uuid.UUID,
	choice domain.VoteChoice,
) (ports.ProtocolRecord, ports.PollRoundRecord, *int, error) {
	d := s.drafts
	none := func(err error) (ports.ProtocolRecord, ports.PollRoundRecord, *int, error) {
		return ports.ProtocolRecord{}, ports.PollRoundRecord{}, nil, err
	}
	by, err := d.member(ctx, association)
	if err != nil {
		return none(err)
	}
	if ok, err := d.protocols.Hold(ctx, association, protocolID); err != nil || !ok {
		if err == nil {
			err = ErrProtocolNotFound
		}
		return none(err)
	}
	rec, _, err := d.item(ctx, association, protocolID, itemID)
	if err != nil {
		return none(err)
	}
	i := slices.IndexFunc(rec.PollRounds, func(r ports.PollRoundRecord) bool { return r.Number == number })
	if i < 0 {
		return none(ErrPollRoundNotFound)
	}
	switch domain.ProtocolState(rec.State) {
	case domain.ProtocolSigned:
		return none(&domain.DomainError{Code: domain.CodeProtocolLocked})
	case domain.ProtocolWithdrawn:
		return none(&domain.DomainError{Code: domain.CodeTransitionDenied})
	}
	round := rec.PollRounds[i]
	restored := domain.RestorePollRound(round.Number, round.Revision, round.ClosedAt != nil, round.Votes)
	before := restored.Tally(itemID.String()).Votes
	p := domain.RestoreProtocol(domain.ProtocolState(rec.State), rec.Revision, 0)
	if err := restored.Cast(p, by.String(), memberID.String(), itemID.String(), choice, d.now().UTC()); err != nil {
		return none(err)
	}
	if !slices.ContainsFunc(before, func(v domain.PollVote) bool { return v.MemberID == by.String() && v.Choice == choice }) {
		if err := d.protocols.AddVote(ctx, association, round.ID, itemID, by, choice); err != nil {
			return none(err)
		}
		if rec, err = d.record(ctx, association, protocolID); err != nil {
			return none(err)
		}
		round = rec.PollRounds[i]
	}
	notVoted, err := d.membersNotVoted(ctx, association, rec)
	if err != nil {
		return none(err)
	}
	return rec, round, notVoted, nil
}

// Return takes a protocol готовий до голосування or готовий до підпису back to чернетка (AC-103): a new revision, an
// open round closed with its votes kept and no longer counted, every PDF void, the number released. It runs on the
// transaction in ctx.
func (s *PollService) Return(ctx context.Context, association, protocolID uuid.UUID, revision int) (ProtocolView, error) {
	d := s.drafts
	rec, err := d.record(ctx, association, protocolID)
	if err != nil {
		return ProtocolView{}, err
	}
	by, err := d.member(ctx, association)
	if err != nil {
		return ProtocolView{}, err
	}
	at := d.now().UTC()
	p := domain.RestoreProtocol(domain.ProtocolState(rec.State), rec.Revision, 0)
	eff, err := p.ReturnToDraft(revision, by.String(), at)
	if err != nil {
		return ProtocolView{}, err
	}
	// Releasing a number is under the register's lock. The write below refuses a protocol that was finished meanwhile.
	from, start := rec.State, 0
	if domain.ProtocolState(from) == domain.ProtocolReadyForSigning {
		if start, err = d.lockRegister(ctx, association); err != nil {
			return ProtocolView{}, err
		}
	}
	rec.State, rec.Revision, rec.Number, rec.Items = string(p.State()), p.Revision(), nil, nil // no row under the protocol changes
	rec.Transitions = append(rec.Transitions, ports.TransitionRecord{
		ID: newID(), From: &from, To: rec.State, Revision: rec.Revision, ActorMemberID: &by, At: at,
	})
	if err := d.protocols.ReturnToDraft(ctx, association, rec, revision, from, eff, by); err != nil {
		return ProtocolView{}, err
	}
	if domain.ProtocolState(from) == domain.ProtocolReadyForSigning {
		if err := d.syncRegister(ctx, association, start); err != nil {
			return ProtocolView{}, err
		}
	}
	return d.Get(ctx, association, protocolID)
}
