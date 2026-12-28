package app

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
	"golang.org/x/sync/errgroup"

	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/domain"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/ports"
	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/db"
	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/kyivday"
)

// Every final PDF is made here: the end of the vote, another number, another meeting date and the renumbering
// (ADR-0024). Each says what it needs in a plan; issue does the rest.

const (
	// parallelUploads bounds how many PDFs of a renumbering go to the storage at once.
	parallelUploads = 4
	// finishAttempts bounds how often a finish starts over when another protocol takes the number it laid out.
	finishAttempts = 3
	// pdfUploadsTimeout bounds all the uploads of one action, pdfRecordTimeout the transaction that records them.
	// Both are detached from the request: a client that leaves would otherwise lose the answer about a file the
	// storage did keep, and nobody would remove it.
	pdfUploadsTimeout = 3 * time.Minute
	pdfRecordTimeout  = 30 * time.Second
)

// finalPDF is one protocol a plan gives a final PDF. It is comparable: a second reading that differs in anything
// the layout relied on refuses the action.
type finalPDF struct {
	id, meeting uuid.UUID
	revision    int    // the one read
	state       string // ready_for_vote when the vote is being finished, signed when only the number moves
	number      int    // to print and hold
	was, date   string // the meeting date read and the one to print, YYYY-MM-DD
	frozen      string // the voted content, empty of a signed protocol
}

// signed reports a protocol on paper: it gets the number alone, no PDF (AC-138).
func (t finalPDF) signed() bool { return t.state == string(domain.ProtocolSigned) }

// stores reports a plan that puts a file into the storage; one of signed protocols alone does not.
func stores(planned []finalPDF) bool {
	return slices.ContainsFunc(planned, func(t finalPDF) bool { return !t.signed() })
}

// plan reads and checks, on the transaction in ctx, what an action would issue; nothing when nothing would change.
type plan func(ctx context.Context) ([]finalPDF, error)

// issue lays out, uploads and records what the plan says, all or nothing: the plan is read in a short transaction,
// the files are uploaded outside any, and one transaction takes the locks, reads the plan again and writes when it
// is the same, answering moved when not. On any error the uploaded files are removed. connected is false while the
// association has no storage: only an action with something to issue needs one. Once the plan is read a client that
// leaves stops nothing; the uploads end by uploadBy.
func (s *PollService) issue(ctx context.Context, association uuid.UUID, connected bool, moved error, uploadBy time.Time,
	read plan,
) error {
	var (
		planned []finalPDF
		store   ports.Files
		account string
	)
	err := db.InScope(ctx, func(ctx context.Context) error {
		var err error
		if planned, err = read(ctx); err != nil || len(planned) == 0 {
			return err
		}
		if !stores(planned) {
			return nil // nothing goes to the storage
		}
		if !connected {
			return &domain.DomainError{Code: domain.CodeDriveNotConnected}
		}
		if account, err = holdWritable(ctx, s.hold, association); err != nil {
			return err
		}
		store, err = resolveFiles(ctx, s.files, association)
		return err
	})
	if err != nil || len(planned) == 0 {
		return err
	}

	copies := make([]ports.NewPrintCopy, len(planned))
	pdfs, dates := make([][]byte, len(planned)), make([]time.Time, len(planned))
	for i, t := range planned {
		if t.signed() {
			continue
		}
		var content domain.Printed
		if err := json.Unmarshal([]byte(t.frozen), &content); err != nil {
			return fmt.Errorf("protocol %s: frozen content: %w", t.id, err)
		}
		if dates[i], err = time.Parse(time.DateOnly, t.date); err != nil {
			return err
		}
		content.Finalize(t.number, dates[i])
		if pdfs[i], err = s.printer.Print(content); err != nil {
			return fmt.Errorf("protocol %s: %w", t.id, err)
		}
		copies[i] = ports.NewPrintCopy{
			ProtocolID: t.id, Revision: t.revision + 1, Number: &t.number, CopyID: newID(), FileID: newID(),
			FileName: fmt.Sprintf("Протокол № %d від %s.pdf", t.number, dates[i].Format("02.01.2006")),
		}
	}

	// After a failure no further upload starts; those under way end, so that every file made is known and removed.
	var (
		g      errgroup.Group
		failed atomic.Bool
	)
	g.SetLimit(parallelUploads)
	detached := context.WithoutCancel(ctx)
	files, cancel := context.WithDeadline(detached, uploadBy)
	defer cancel()
	for i := range copies {
		g.Go(func() error {
			if planned[i].signed() || failed.Load() {
				return nil
			}
			stored, err := upload(files, store, copies[i].ProtocolID, dates[i], copies[i].FileName, "application/pdf", pdfs[i])
			if err != nil {
				failed.Store(true)
				return err
			}
			copies[i].Stored = stored
			return nil
		})
	}
	if err = g.Wait(); err == nil {
		rows, cancelRows := context.WithTimeout(detached, pdfRecordTimeout)
		defer cancelRows()
		err = s.commit(rows, association, account, planned, copies, moved, read)
	}
	if err != nil {
		cleanup, cancelCleanup := context.WithTimeout(detached, storageCleanupTimeout)
		defer cancelCleanup()
		for _, c := range copies {
			if c.Stored.ID != "" {
				removeOrphanWithin(cleanup, store, c.Stored.ID, err)
			}
		}
	}
	return err
}

// commit writes the planned PDFs in one transaction. The locks are taken in the order of every writer: the meeting,
// the register, the protocols by id.
func (s *PollService) commit(ctx context.Context, association uuid.UUID, account string, planned []finalPDF,
	copies []ports.NewPrintCopy, moved error, read plan,
) error {
	d := s.drafts
	var by uuid.UUID
	err := db.InScope(ctx, func(ctx context.Context) error {
		var err error
		if stores(planned) {
			if err = holdSame(ctx, s.hold, association, account); err != nil {
				return err
			}
		}
		if by, err = d.member(ctx, association); err != nil {
			return err
		}
		for _, t := range planned {
			if t.date != t.was {
				if err := d.protocols.LockMeeting(ctx, association, t.meeting); err != nil {
					return err
				}
			}
		}
		start, err := d.lockRegister(ctx, association)
		if err != nil {
			return err
		}
		byID := slices.SortedFunc(slices.Values(planned), func(a, b finalPDF) int { return strings.Compare(a.id.String(), b.id.String()) })
		ids := make([]uuid.UUID, len(byID))
		for i, t := range byID {
			ids[i] = t.id
			if err := d.protocols.Lock(ctx, association, t.id, t.revision); err != nil {
				if de, ok := errors.AsType[*domain.DomainError](err); ok && de.Code == domain.CodeRevisionConflict {
					return moved
				}
				return err
			}
		}
		now, err := read(ctx)
		if err != nil {
			return err
		}
		if !slices.Equal(planned, now) {
			return moved
		}

		// UNIQUE (association_id, number): numbers that change hands are free first.
		if err := d.protocols.ClearNumbers(ctx, association, ids); err != nil {
			return err
		}
		for i, t := range planned {
			if t.date != t.was {
				meeting, err := d.meetings.Get(ctx, association, t.meeting)
				if err != nil {
					return err
				}
				date, err := time.Parse(time.DateOnly, t.date)
				if err != nil {
					return err
				}
				if err := d.meetings.Update(ctx, association, moveMeeting(meeting, date)); err != nil {
					return err
				}
			}
			// What the write reads: no row under the protocol changes, and only a new transition is added.
			rec := ports.ProtocolRecord{
				ID: t.id, State: string(domain.ProtocolReadyForSigning), Revision: t.revision + 1, Number: &t.number,
			}
			if t.signed() {
				rec.State = t.state
				if err := d.protocols.Write(ctx, association, rec, t.revision, t.state); err != nil {
					return err
				}
				continue
			}
			if t.state != rec.State {
				rec.Transitions = []ports.TransitionRecord{{
					ID: newID(), From: &t.state, To: rec.State, Revision: rec.Revision, ActorMemberID: &by, At: d.now().UTC(),
				}}
			}
			copies[i].ByMemberID = by
			if err := d.protocols.AddFinalCopy(ctx, association, rec, t.revision, t.state, copies[i]); err != nil {
				return err
			}
		}
		return d.syncRegister(ctx, association, start)
	})
	if err == nil {
		for i, c := range copies {
			if planned[i].signed() {
				slog.InfoContext(ctx, "signed protocol renumbered", "protocol_id", planned[i].id, "member_id", by)
				continue
			}
			slog.InfoContext(ctx, "protocol pdf made", "protocol_id", c.ProtocolID, "print_copy_id", c.CopyID, "member_id", by)
		}
	}
	return err
}

// target is rec as a plan issues it: the number and date it has, unless the action says otherwise.
func (s *PollService) target(ctx context.Context, association uuid.UUID, rec ports.ProtocolRecord) (finalPDF, error) {
	d := s.drafts
	meeting, err := d.meetings.Get(ctx, association, rec.MeetingID)
	if err != nil {
		return finalPDF{}, err
	}
	var frozen []byte
	if domain.ProtocolState(rec.State) != domain.ProtocolSigned {
		if frozen, err = d.protocols.Frozen(ctx, association, rec.ID); err != nil {
			return finalPDF{}, fmt.Errorf("protocol %s: frozen content: %w", rec.ID, err)
		}
	}
	date := kyivday.Today(meeting.HeldAt).Format(time.DateOnly)
	t := finalPDF{
		id: rec.ID, meeting: rec.MeetingID, revision: rec.Revision, state: rec.State, was: date, date: date,
		frozen: string(frozen),
	}
	if rec.Number != nil {
		t.number = *rec.Number
	}
	return t, nil
}

// read is the protocol after an action, on a transaction of its own.
func (s *PollService) read(ctx context.Context, association, protocolID uuid.UUID) (out ProtocolView, err error) {
	err = db.InScope(ctx, func(ctx context.Context) error {
		out, err = s.drafts.Get(ctx, association, protocolID)
		return err
	})
	return out, err
}

// Finish ends the vote (AC-115): the protocol takes the next number, gets the final PDF of the voted content, the
// round is closed by the signed-in member and the protocol is готовий до підпису. Missing votes do not block.
func (s *PollService) Finish(ctx context.Context, association, protocolID uuid.UUID, round, revision int, connected bool,
) (ProtocolView, error) {
	d := s.drafts
	moved := &domain.DomainError{Code: domain.CodeRevisionConflict}
	read := func(ctx context.Context) ([]finalPDF, error) {
		rec, err := d.record(ctx, association, protocolID)
		if err != nil {
			return nil, err
		}
		i := slices.IndexFunc(rec.PollRounds, func(r ports.PollRoundRecord) bool { return r.Number == round })
		if i < 0 {
			return nil, ErrPollRoundNotFound
		}
		p := domain.RestoreProtocol(domain.ProtocolState(rec.State), rec.Revision, 0)
		if err := p.FinishVote(revision, "", d.now()); err != nil {
			return nil, err
		}
		if rec.PollRounds[i].ClosedAt != nil {
			return nil, &domain.DomainError{Code: domain.CodePollNotOpen}
		}
		t, err := s.target(ctx, association, rec)
		if err != nil {
			return nil, err
		}
		current, err := d.settings.Current(ctx, association)
		if err != nil {
			return nil, err
		}
		if t.number, err = d.nextNumber(ctx, association, current.Settings.RegisterStartNumber); err != nil {
			return nil, err
		}
		return []finalPDF{t}, nil
	}
	var err error
	uploadBy := time.Now().Add(pdfUploadsTimeout)
	for range finishAttempts {
		// Another finish taking the number is an ordinary race: lay out again with the next one.
		if err = s.issue(ctx, association, connected, moved, uploadBy, read); !errors.Is(err, moved) {
			break
		}
		ctx = context.WithoutCancel(ctx) // the plan was read, so the action goes on without the client
	}
	if err != nil {
		return ProtocolView{}, err
	}
	return s.read(ctx, association, protocolID)
}

// amend is the plan of a change to one protocol готовий до підпису: change says what differs, false for nothing.
func (s *PollService) amend(association, protocolID uuid.UUID, revision int,
	change func(ctx context.Context, t *finalPDF) (bool, error),
) plan {
	return func(ctx context.Context) ([]finalPDF, error) {
		rec, err := s.drafts.record(ctx, association, protocolID)
		if err != nil {
			return nil, err
		}
		if err := domain.RestoreProtocol(domain.ProtocolState(rec.State), rec.Revision, 0).Amend(revision); err != nil {
			return nil, err
		}
		t, err := s.target(ctx, association, rec)
		if err != nil {
			return nil, err
		}
		if changed, err := change(ctx, &t); err != nil || !changed {
			return nil, err
		}
		return []finalPDF{t}, nil
	}
}

// SetNumber gives the protocol готовий до підпису another number and a new final PDF (AC-101). *domain.DomainError
// governance.protocol_number_taken for one another protocol holds. The number it has changes nothing.
func (s *PollService) SetNumber(ctx context.Context, association, protocolID uuid.UUID, number, revision int, connected bool,
) (ProtocolView, error) {
	read := s.amend(association, protocolID, revision, func(ctx context.Context, t *finalPDF) (bool, error) {
		if t.number == number {
			return false, nil
		}
		taken, err := s.drafts.settings.repo.NumberTaken(ctx, association, protocolID, number)
		if err != nil {
			return false, err
		}
		if taken {
			return false, &domain.DomainError{Code: domain.CodeProtocolNumberTaken}
		}
		t.number = number
		return true, nil
	})
	if err := s.issue(ctx, association, connected, &domain.DomainError{Code: domain.CodeRevisionConflict},
		time.Now().Add(pdfUploadsTimeout), read); err != nil {
		return ProtocolView{}, err
	}
	return s.read(ctx, association, protocolID)
}

// SetDate moves the meeting of the protocol готовий до підпису to date (midnight UTC of the calendar date) and makes
// a new final PDF (AC-116). The voted content stays as it is. The date it has changes nothing.
func (s *PollService) SetDate(ctx context.Context, association, protocolID uuid.UUID, date time.Time, revision int, connected bool,
) (ProtocolView, error) {
	read := s.amend(association, protocolID, revision, func(_ context.Context, t *finalPDF) (bool, error) {
		t.date = date.Format(time.DateOnly)
		return t.date != t.was, nil
	})
	if err := s.issue(ctx, association, connected, &domain.DomainError{Code: domain.CodeRevisionConflict},
		time.Now().Add(pdfUploadsTimeout), read); err != nil {
		return ProtocolView{}, err
	}
	return s.read(ctx, association, protocolID)
}

// DateChange is what a new meeting date would mean for a protocol, to warn about (AC-116).
type DateChange struct {
	BoardDiffers, DateInTexts, TypedDateInTexts bool
}

// DateChange reads, on the transaction in ctx, what moving the meeting of the protocol готовий до підпису to date
// would mean.
func (s *PollService) DateChange(ctx context.Context, association, protocolID uuid.UUID, date time.Time) (DateChange, error) {
	d := s.drafts
	rec, err := d.record(ctx, association, protocolID)
	if err != nil {
		return DateChange{}, err
	}
	if err := domain.RestoreProtocol(domain.ProtocolState(rec.State), rec.Revision, 0).Amend(rec.Revision); err != nil {
		return DateChange{}, err
	}
	t, err := s.target(ctx, association, rec)
	if err != nil {
		return DateChange{}, err
	}
	var content domain.Printed
	if err := json.Unmarshal([]byte(t.frozen), &content); err != nil {
		return DateChange{}, fmt.Errorf("protocol %s: frozen content: %w", protocolID, err)
	}
	current, err := time.Parse(time.DateOnly, t.was)
	if err != nil {
		return DateChange{}, err
	}
	board, err := d.board(ctx, association, date)
	if err != nil {
		return DateChange{}, err
	}
	typed := content.TypesDate(current)
	// Texts were typed for the voted date, which an earlier move left behind.
	if content.MeetingDate != date.Format(time.DateOnly) {
		voted, err := time.Parse(time.DateOnly, content.MeetingDate)
		if err != nil {
			return DateChange{}, err
		}
		typed = typed || content.TypesDate(voted)
	}
	frozen := map[uuid.UUID]bool{}
	for _, m := range content.Board {
		frozen[m.ID] = true
	}
	return DateChange{
		BoardDiffers: len(board) != len(frozen) ||
			slices.ContainsFunc(board, func(e ports.RosterEntry) bool { return !frozen[e.ID] }),
		DateInTexts:      content.InsertsDate(),
		TypedDateInTexts: typed,
	}, nil
}

// Renumber is one protocol whose number the renumbering changes.
type Renumber struct {
	ProtocolID           uuid.UUID
	Revision             int
	MeetingDate          time.Time // midnight UTC of the calendar date
	OldNumber, NewNumber int
	Signed               bool
	PaperNumber          *int // on the signed paper, nil before signing
}

// AcceptedNumber is one line of the list a person accepted.
type AcceptedNumber struct {
	ProtocolID          uuid.UUID
	Revision, NewNumber int
}

// Renumbering is what «Перенумерувати за датами» would change.
type Renumbering struct {
	Items []Renumber
	// OutOfOrder says that some number is smaller than that of an earlier meeting date; without it the items only
	// close gaps.
	OutOfOrder bool
}

// Renumbering lists, on the transaction in ctx, what «Перенумерувати за датами» would change, in the new order
// (AC-117): numbers from the settings' first one by meeting date, then by when the number was given, then id. The
// protocols готовий до підпису and підписаний move; the numbers of others, the withdrawn, are skipped.
func (s *PollService) Renumbering(ctx context.Context, association uuid.UUID) (Renumbering, error) {
	held, err := s.drafts.protocols.Numbered(ctx, association)
	if err != nil {
		return Renumbering{}, err
	}
	kept := map[int]bool{}
	var moving []ports.NumberedProtocol
	for _, p := range held {
		if st := domain.ProtocolState(p.State); st == domain.ProtocolReadyForSigning || st == domain.ProtocolSigned {
			moving = append(moving, p)
		} else {
			kept[p.Number] = true
		}
	}
	// By date, then number: the numbers rise all the way unless one date is behind an earlier one.
	slices.SortFunc(held, func(a, b ports.NumberedProtocol) int {
		return cmp.Or(kyivday.Today(a.HeldAt).Compare(kyivday.Today(b.HeldAt)), cmp.Compare(a.Number, b.Number))
	})
	out := Renumbering{
		Items:      []Renumber{},
		OutOfOrder: !slices.IsSortedFunc(held, func(a, b ports.NumberedProtocol) int { return cmp.Compare(a.Number, b.Number) }),
	}
	if len(moving) == 0 {
		return out, nil
	}
	current, err := s.drafts.settings.Current(ctx, association)
	if err != nil {
		return Renumbering{}, err
	}
	slices.SortFunc(moving, func(a, b ports.NumberedProtocol) int {
		return cmp.Or(kyivday.Today(a.HeldAt).Compare(kyivday.Today(b.HeldAt)), a.NumberedAt.Compare(b.NumberedAt),
			strings.Compare(a.ID.String(), b.ID.String()))
	})
	number := current.Settings.RegisterStartNumber
	for _, p := range moving {
		for kept[number] {
			number++
		}
		if p.Number != number {
			out.Items = append(out.Items, Renumber{
				ProtocolID: p.ID, Revision: p.Revision, MeetingDate: kyivday.Today(p.HeldAt), OldNumber: p.Number, NewNumber: number,
				Signed: domain.ProtocolState(p.State) == domain.ProtocolSigned, PaperNumber: p.PaperNumber,
			})
		}
		number++
	}
	return out, nil
}

// ApplyRenumbering changes the numbers of the accepted list, and the final PDFs of those not signed yet, in one transaction, when it is still what
// Renumbering says; otherwise *domain.DomainError governance.renumbering_changed (AC-118). It returns the applied
// lines and whether the numbers are still out of order, as a withdrawn one may leave them.
func (s *PollService) ApplyRenumbering(ctx context.Context, association uuid.UUID, accepted []AcceptedNumber, connected bool,
) (Renumbering, error) {
	changed := &domain.DomainError{Code: domain.CodeRenumberingChanged}
	want := make(map[AcceptedNumber]bool, len(accepted))
	for _, a := range accepted {
		want[a] = true
	}
	applied := []Renumber{}
	read := func(ctx context.Context) ([]finalPDF, error) {
		list, err := s.Renumbering(ctx, association)
		if err != nil {
			return nil, err
		}
		items := list.Items
		if len(items) != len(accepted) || len(want) != len(accepted) {
			return nil, changed
		}
		out := make([]finalPDF, len(items))
		for i, it := range items {
			if !want[AcceptedNumber{ProtocolID: it.ProtocolID, Revision: it.Revision, NewNumber: it.NewNumber}] {
				return nil, changed
			}
			rec, err := s.drafts.record(ctx, association, it.ProtocolID)
			if err != nil {
				return nil, err
			}
			if out[i], err = s.target(ctx, association, rec); err != nil {
				return nil, err
			}
			out[i].number = it.NewNumber
		}
		applied = items
		return out, nil
	}
	if err := s.issue(ctx, association, connected, changed, time.Now().Add(pdfUploadsTimeout), read); err != nil {
		return Renumbering{}, err
	}
	var after Renumbering
	err := db.InScope(ctx, func(ctx context.Context) (err error) {
		after, err = s.Renumbering(ctx, association)
		return err
	})
	return Renumbering{Items: applied, OutOfOrder: after.OutOfOrder}, err
}
