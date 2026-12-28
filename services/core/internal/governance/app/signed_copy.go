package app

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"golang.org/x/sync/errgroup"

	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/domain"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/ports"
	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/db"
	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/kyivday"
)

// The signed copy of a protocol and its corrections (ADR-0026), on the engine of the final PDF: check in a short
// transaction, upload outside any, record in one, remove the upload when that fails.

// maxReasonLen is the longest reason of a correction.
const maxReasonLen = 1000

// SignedLock is what a person sends to lock a protocol: the current final PDF that was signed, the scan and the
// facts read on the paper.
type SignedLock struct {
	PrintCopyID uuid.UUID
	Scan        []byte
	Facts       domain.MeetingFacts
}

// SignedCorrection replaces one version; a nil Scan keeps its scan.
type SignedCorrection struct {
	VersionID uuid.UUID
	Reason    string
	Scan      []byte
	Facts     domain.MeetingFacts
}

// signing is a protocol that may be locked with the lock sent.
type signing struct {
	rec     ports.ProtocolRecord
	signed  domain.Protocol // rec after the lock
	printed domain.Printed  // as on the signed PDF
	date    time.Time
	copy    ports.PrintCopyRecord
	items   []uuid.UUID
}

// Lock uploads the signed scan and locks the protocol готовий до підпису with it and the facts (AC-14): the signed
// snapshot, the registry entries and the state in one transaction.
func (s *PollService) Lock(ctx context.Context, association, protocolID uuid.UUID, in SignedLock, connected bool,
) (ports.SignedProtocol, error) {
	none := ports.SignedProtocol{}
	var (
		was     signing
		store   ports.Files
		account string
		by      uuid.UUID
		media   string
	)
	err := db.InScope(ctx, func(ctx context.Context) error {
		var err error
		if by, err = s.drafts.member(ctx, association); err != nil {
			return err
		}
		if was, err = s.signing(ctx, association, protocolID, in, by); err != nil {
			return err
		}
		if media, err = checkScan(in.Scan); err != nil {
			return err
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
	if err != nil {
		return none, err
	}

	scan, err := s.uploadScan(ctx, store, protocolID, was.printed.Number, was.date, media, in.Scan, by)
	if err != nil {
		return none, err
	}
	var (
		snapshot uuid.UUID
		files    []domain.SignedFile
	)
	record, cancel := context.WithTimeout(context.WithoutCancel(ctx), pdfRecordTimeout)
	defer cancel()
	err = db.InScope(record, func(ctx context.Context) error {
		if err := holdSame(ctx, s.hold, association, account); err != nil {
			return err
		}
		d := s.drafts
		var err error
		if by, err = d.member(ctx, association); err != nil {
			return err
		}
		if err := d.protocols.Lock(ctx, association, protocolID, was.rec.Revision); err != nil {
			return err
		}
		now, err := s.signing(ctx, association, protocolID, in, by)
		if err != nil {
			return err
		}
		snapshot, files, err = s.addSigned(ctx, association, now, in.Facts, scan, by)
		return err
	})
	if err != nil {
		removeOrphan(ctx, store, scan.DriveFileID, err)
		return none, err
	}
	slog.InfoContext(ctx, "protocol signed", "protocol_id", protocolID, "snapshot_id", snapshot, "member_id", by)
	markReadOnly(ctx, store, protocolID, files)
	return s.signedProtocol(ctx, association, protocolID)
}

// signing reads and checks, on the transaction in ctx, what a lock would sign: the state, then the PDF, then the facts.
func (s *PollService) signing(ctx context.Context, association, protocolID uuid.UUID, in SignedLock, by uuid.UUID,
) (signing, error) {
	d := s.drafts
	rec, err := d.record(ctx, association, protocolID)
	if err != nil {
		return signing{}, err
	}
	out := signing{rec: rec, signed: *domain.RestoreProtocol(domain.ProtocolState(rec.State), rec.Revision, 0)}
	probe := out.signed
	if _, err := probe.Sign(rec.Revision, by.String(), d.now()); err != nil {
		return signing{}, err
	}
	i := slices.IndexFunc(rec.PrintCopies, func(c ports.PrintCopyRecord) bool { return c.VoidedAt == nil })
	if i < 0 || rec.PrintCopies[i].ID != in.PrintCopyID || rec.Number == nil {
		return signing{}, &domain.DomainError{Code: domain.CodeRevisionConflict}
	}
	out.copy = rec.PrintCopies[i]
	if out.printed, out.date, err = s.finalized(ctx, association, rec); err != nil {
		return signing{}, err
	}
	var board []uuid.UUID
	board, out.items = onPaper(out.printed)
	if _, err := out.signed.SignWithFacts(rec.Revision, in.Facts, board, out.items, by.String(), d.now().UTC()); err != nil {
		return signing{}, err
	}
	return out, nil
}

// finalized is what the final PDF of a protocol that holds a number says, and the date of its meeting.
func (s *PollService) finalized(ctx context.Context, association uuid.UUID, rec ports.ProtocolRecord,
) (domain.Printed, time.Time, error) {
	d := s.drafts
	var printed domain.Printed
	meeting, err := d.meetings.Get(ctx, association, rec.MeetingID)
	if err != nil {
		return printed, time.Time{}, err
	}
	frozen, err := d.protocols.Frozen(ctx, association, rec.ID)
	if err == nil {
		err = json.Unmarshal(frozen, &printed)
	}
	if err != nil {
		return printed, time.Time{}, fmt.Errorf("protocol %s: frozen content: %w", rec.ID, err)
	}
	date := kyivday.Today(meeting.HeldAt)
	printed.Finalize(*rec.Number, date)
	return printed, date, nil
}

// onPaper are the ids of the board and of the agenda items as printed.
func onPaper(p domain.Printed) (board, items []uuid.UUID) {
	for _, m := range p.Board {
		board = append(board, m.ID)
	}
	for _, it := range p.Items {
		items = append(items, it.ID)
	}
	return board, items
}

// addSigned writes the first signed version, the registry entries and the state on the transaction in ctx, and
// returns the files the snapshot pins.
func (s *PollService) addSigned(ctx context.Context, association uuid.UUID, v signing, facts domain.MeetingFacts,
	scan domain.SignedFile, by uuid.UUID,
) (uuid.UUID, []domain.SignedFile, error) {
	d := s.drafts
	versions, err := s.cited(ctx, association, v)
	if err != nil {
		return uuid.Nil, nil, err
	}
	ids := []uuid.UUID{v.copy.File.ID}
	for _, doc := range versions {
		ids = append(ids, doc.File.ID)
	}
	stored, err := d.protocols.SignedFiles(ctx, association, ids)
	if err != nil {
		return uuid.Nil, nil, err
	}
	at := d.now().UTC()
	payload := domain.SignedPayload{
		Printed: v.printed, Documents: []domain.SignedDocument{},
		PrintCopy: domain.SignedPrintCopy{
			ID: v.copy.ID, ProtocolRevision: v.copy.Revision, Number: v.printed.Number, File: stored[v.copy.File.ID],
			RequestedByMemberID: v.copy.RequestedByMemberID, CreatedAt: v.copy.CreatedAt.UTC(),
		},
		MeetingFacts: facts.Signed(v.items, scan, by, at),
		PollHistory:  pollHistory(v.rec),
	}
	files := []domain.SignedFile{payload.PrintCopy.File, scan}
	for _, doc := range versions {
		file := stored[doc.File.ID]
		payload.Documents = append(payload.Documents, domain.SignedDocument{ID: doc.ID, File: file})
		files = append(files, file)
	}
	entries, err := s.registryEntries(ctx, association, v.printed)
	if err != nil {
		return uuid.Nil, nil, err
	}

	rec, from := v.rec, v.rec.State
	rec.State, rec.Revision, rec.Items = string(v.signed.State()), v.signed.Revision(), nil // no row under the protocol changes
	rec.Transitions = []ports.TransitionRecord{{
		ID: newID(), From: &from, To: rec.State, Revision: rec.Revision, ActorMemberID: &by, At: at,
	}}
	if err := d.protocols.Write(ctx, association, rec, v.rec.Revision, from); err != nil {
		return uuid.Nil, nil, err
	}
	snapshot := ports.NewSignedSnapshot{
		ID: newID(), ProtocolID: rec.ID, Number: v.printed.Number, MeetingDate: v.date, ByMemberID: by, Scan: &scan, Entries: entries,
	}
	return snapshot.ID, files, s.addSnapshot(ctx, association, snapshot, payload)
}

// addSnapshot fingerprints the payload and stores the version.
func (s *PollService) addSnapshot(ctx context.Context, association uuid.UUID, v ports.NewSignedSnapshot, payload domain.SignedPayload) error {
	canonical, err := domain.SnapshotPayload(payload)
	if err != nil {
		return err
	}
	fingerprint, err := domain.Snapshot{
		SchemaVersion: domain.SignedSchemaVersion, Kind: domain.SnapshotSigned, ProtocolID: v.ProtocolID.String(),
		Number: v.Number, MeetingDate: v.MeetingDate, Payload: canonical,
	}.Fingerprint()
	if err != nil {
		return err
	}
	if v.Fingerprint, err = hex.DecodeString(fingerprint); err != nil {
		return err
	}
	if v.Payload, err = json.Marshal(payload); err != nil {
		return err
	}
	return s.drafts.protocols.AddSignedSnapshot(ctx, association, v)
}

// cited are the document versions the items rest on, each once: those the printed cards name, else the version the
// page shows now.
func (s *PollService) cited(ctx context.Context, association uuid.UUID, v signing) ([]ports.LibraryDocument, error) {
	view, err := s.drafts.Get(ctx, association, v.rec.ID)
	if err != nil {
		return nil, err
	}
	var ids []uuid.UUID
	for _, it := range v.printed.Items {
		for _, shown := range view.ItemDocuments[it.ID] {
			named := len(ids)
			for _, c := range it.Cards {
				if c.ItemDocumentID == shown.ID {
					ids = append(ids, c.DocumentID)
				}
			}
			if named == len(ids) {
				ids = append(ids, shown.Document.ID)
			}
		}
	}
	var out []ports.LibraryDocument
	for _, id := range ids {
		if slices.ContainsFunc(out, func(d ports.LibraryDocument) bool { return d.ID == id }) {
			continue
		}
		doc, ok, err := s.drafts.documents.Get(ctx, association, id)
		if err != nil {
			return nil, err
		}
		if !ok {
			return nil, fmt.Errorf("protocol %s: cited document %s is gone", v.rec.ID, id)
		}
		out = append(out, doc)
	}
	return out, nil
}

// registryEntries take each item's counterparty and «Сума до сплати» from one printed card revision: the first with
// a total, else the first.
func (s *PollService) registryEntries(ctx context.Context, association uuid.UUID, printed domain.Printed,
) ([]ports.NewRegistryEntry, error) {
	var ids []uuid.UUID
	for _, it := range printed.Items {
		for _, c := range it.Cards {
			ids = append(ids, c.DocumentID)
		}
	}
	var revisions []domain.CardRevision
	if len(ids) > 0 {
		var err error
		if revisions, err = s.drafts.documents.Cards(ctx, association, ids); err != nil {
			return nil, err
		}
	}
	out := make([]ports.NewRegistryEntry, len(printed.Items))
	for i, it := range printed.Items {
		out[i] = ports.NewRegistryEntry{AgendaItemID: it.ID, Subject: it.Subject}
		var from *domain.DocumentCard
		for _, c := range it.Cards {
			j := slices.IndexFunc(revisions, func(r domain.CardRevision) bool {
				return r.DocumentID == c.DocumentID && r.Card.Revision == c.Revision
			})
			if j < 0 {
				continue
			}
			if card := &revisions[j].Card; from == nil || from.Total.Kopiyky == nil && card.Total.Kopiyky != nil {
				from = card
			}
		}
		if from != nil {
			out[i].Counterparty, out[i].AmountKopiyky = from.Counterparty, from.Total.Kopiyky
		}
	}
	return out, nil
}

// pollHistory is every round as the protocol page showed it: the round that gave the number stays counted.
func pollHistory(rec ports.ProtocolRecord) []domain.SignedPollRound {
	out := make([]domain.SignedPollRound, len(rec.PollRounds))
	for i, r := range rec.PollRounds {
		round := domain.RestorePollRound(r.Number, r.Revision, r.ClosedAt != nil && i != len(rec.PollRounds)-1, r.Votes)
		out[i] = domain.SignedPollRound{
			ID: r.ID, RoundNumber: r.Number, ProtocolRevision: r.Revision, Label: domain.PollInformalLabel,
			OpenedByMemberID: r.OpenedByMemberID, CreatedAt: r.OpenedAt, ClosedAt: r.ClosedAt, ClosedByMemberID: r.ClosedByMemberID,
			Items: make([]domain.SignedPollItem, len(rec.Items)),
		}
		for n, it := range rec.Items {
			tally := round.Tally(it.ID.String())
			item := domain.SignedPollItem{
				AgendaItemID: it.ID, Votes: make([]domain.SignedPollVote, len(tally.Votes)),
				Tally: domain.SignedPollTally{For: tally.For, Against: tally.Against, Abstain: tally.Abstain},
			}
			for k, v := range tally.Votes {
				item.Votes[k] = domain.SignedPollVote{BoardMemberID: uuid.MustParse(v.MemberID), Choice: v.Choice, CreatedAt: v.At}
			}
			out[i].Items[n] = item
		}
	}
	return out
}

// Correct adds a version that replaces the current one with another scan or other facts, and why (AC-136). The text,
// the PDF and the number on the paper stay.
func (s *PollService) Correct(ctx context.Context, association, protocolID uuid.UUID, in SignedCorrection, connected bool,
) (ports.SignedProtocol, error) {
	none := ports.SignedProtocol{}
	in.Reason = strings.TrimSpace(in.Reason)
	var (
		current ports.SignedSnapshot
		payload domain.SignedPayload
		store   ports.Files
		account string
		by      uuid.UUID
		media   string
	)
	// read checks the correction against the current version on the transaction in ctx.
	read := func(ctx context.Context) error {
		var err error
		if by, err = s.drafts.member(ctx, association); err != nil {
			return err
		}
		signed, ok, err := s.registry.SignedProtocol(ctx, association, protocolID)
		if err != nil {
			return err
		}
		if !ok {
			return ErrSignedProtocolNotFound
		}
		if issue := reasonIssue(in.Reason); issue != "" {
			return &domain.CodedFieldsError{Code: domain.CodeReasonRequired, Fields: []domain.FieldIssue{{Pointer: "/reason", Detail: issue}}}
		}
		current = signed.Versions[0]
		if current.ID != in.VersionID {
			return &domain.DomainError{Code: domain.CodeSignedCopyChanged}
		}
		payload = domain.SignedPayload{}
		if err := json.Unmarshal(current.Payload, &payload); err != nil {
			return fmt.Errorf("signed snapshot %s: %w", current.ID, err)
		}
		board, items := onPaper(payload.Printed)
		return in.Facts.Validate(board, items)
	}
	err := db.InScope(ctx, func(ctx context.Context) error {
		if err := read(ctx); err != nil || in.Scan == nil {
			return err
		}
		var err error
		if media, err = checkScan(in.Scan); err != nil {
			return err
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
	if err != nil {
		return none, err
	}

	var scan *domain.SignedFile
	if in.Scan != nil {
		f, err := s.uploadScan(ctx, store, protocolID, current.PaperNumber, current.MeetingDate, media, in.Scan, by)
		if err != nil {
			return none, err
		}
		scan = &f
	}
	id := newID()
	record, cancel := context.WithTimeout(context.WithoutCancel(ctx), pdfRecordTimeout)
	defer cancel()
	// No row lock: of two corrections of one version the unique index lets one in.
	err = db.InScope(record, func(ctx context.Context) error {
		// Only a new scan went to the storage: a correction of the facts alone is allowed during a move.
		if scan != nil {
			if err := holdSame(ctx, s.hold, association, account); err != nil {
				return err
			}
		}
		if err := read(ctx); err != nil {
			return err
		}
		_, items := onPaper(payload.Printed)
		kept := payload.MeetingFacts.SignedScan
		if scan != nil {
			kept = *scan
		}
		payload.MeetingFacts = in.Facts.Signed(items, kept, by, s.drafts.now().UTC())
		payload.Reason = &in.Reason
		return s.addSnapshot(ctx, association, ports.NewSignedSnapshot{
			ID: id, ProtocolID: protocolID, Replaces: &current.ID, Number: current.PaperNumber, MeetingDate: current.MeetingDate,
			ByMemberID: by, Scan: scan,
		}, payload)
	})
	if err != nil {
		if scan != nil {
			removeOrphan(ctx, store, scan.DriveFileID, err)
		}
		return none, err
	}
	slog.InfoContext(ctx, "signed protocol corrected", "protocol_id", protocolID, "snapshot_id", id, "member_id", by)
	if scan != nil {
		markReadOnly(ctx, store, protocolID, []domain.SignedFile{*scan})
	}
	return s.signedProtocol(ctx, association, protocolID)
}

// reasonIssue is what is wrong with a trimmed reason, empty when nothing is.
func reasonIssue(reason string) string {
	switch {
	case reason == "" || !utf8.ValidString(reason) || strings.ContainsRune(reason, 0):
		return "is required"
	case utf8.RuneCountInString(reason) > maxReasonLen:
		return "must be at most 1000 characters"
	}
	return ""
}

// checkScan is checkUpload of the part «scan»; the file gets a name of ours, never the person's.
func checkScan(data []byte) (string, error) {
	media, err := checkUpload(Upload{Name: "scan", Data: data})
	if fields, ok := errors.AsType[*domain.CodedFieldsError](err); ok {
		fields.Fields[0].Pointer = "/scan"
	}
	return media, err
}

var scanExtensions = map[string]string{"application/pdf": "pdf", "image/jpeg": "jpg", "image/png": "png"}

// uploadScan puts the scan beside the final PDF. It is detached from the request, as every upload of a protocol.
func (s *PollService) uploadScan(ctx context.Context, store ports.Files, protocol uuid.UUID, number int, date time.Time,
	media string, data []byte, by uuid.UUID,
) (domain.SignedFile, error) {
	name := fmt.Sprintf("Протокол № %d від %s, підписаний.%s", number, date.Format("02.01.2006"), scanExtensions[media])
	files, cancel := context.WithTimeout(context.WithoutCancel(ctx), pdfUploadsTimeout)
	defer cancel()
	stored, err := upload(files, store, protocol, date, name, media, data)
	if err != nil {
		return domain.SignedFile{}, err
	}
	return domain.SignedFile{
		ID: newID(), OriginalName: name, MediaType: media, SizeBytes: stored.Size, SHA256: stored.SHA256, UploadedByMemberID: &by,
		CreatedAt: s.drafts.now().UTC(), DriveFileID: stored.ID, DriveRevisionID: stored.Revision,
	}, nil
}

// markReadOnly asks the storage to keep the signed files as they are, best effort: the record is committed, so a
// failure is only logged.
func markReadOnly(ctx context.Context, store ports.Files, protocol uuid.UUID, files []domain.SignedFile) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), storageCleanupTimeout)
	defer cancel()
	var (
		g      errgroup.Group
		mu     sync.Mutex
		failed []uuid.UUID
	)
	g.SetLimit(parallelUploads)
	for _, f := range files {
		g.Go(func() error {
			if err := store.SetReadOnly(ctx, f.DriveFileID); err != nil {
				mu.Lock()
				defer mu.Unlock()
				failed = append(failed, f.ID)
			}
			return nil
		})
	}
	_ = g.Wait()
	if len(failed) > 0 {
		slog.WarnContext(ctx, "mark signed files read-only failed", "protocol_id", protocol, "file_ids", failed,
			"code", domain.CodeStorageUnavailable)
	}
}

// signedProtocol is the signed protocol after a write, on a transaction of its own.
func (s *PollService) signedProtocol(ctx context.Context, association, protocol uuid.UUID) (out ports.SignedProtocol, err error) {
	err = db.InScope(context.WithoutCancel(ctx), func(ctx context.Context) error {
		var ok bool
		out, ok, err = s.registry.SignedProtocol(ctx, association, protocol)
		if err == nil && !ok {
			err = ErrSignedProtocolNotFound
		}
		return err
	})
	return out, err
}
