package governancetest

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/domain"
	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/db"
)

// PollLabel is the label every poll round carries in the реєстр (AC-41).
const PollLabel = "Попереднє внутрішнє опитування правління — не є голосуванням засідання і не замінює його"

// What SeedSigned prints: the requisites, the one board member and the texts of the one item.
const (
	AssociationName = "ОСББ «Тестове»"
	MemberName      = "Test User One"
	Report          = "Доповідач: Test User One."
	Motion          = "Test motion."
	Decision        = "Затвердити."
)

// SignedSpec describes the one decision of a signed protocol that SeedSigned writes.
type SignedSpec struct {
	Number int // on the paper
	// CurrentNumber is protocols.number after a renumbering; 0 means Number.
	CurrentNumber int
	MeetingDate   time.Time // a calendar date
	Subject       string
	// Counterparty is empty when the decision names none.
	Counterparty string
	// AmountKopiyky is nil when the decision has no amount; the currency is then null too.
	AmountKopiyky *int64
	// LockedBy is the board member who locked the protocol (board_members.id).
	LockedBy uuid.UUID
	// CorrectionsNote is the note of the handwritten corrections; empty means none were reported.
	CorrectionsNote string
	// PrintBytes and ScanBytes, when set, are the real content of the print copy and the signed scan: their
	// sha256 and length replace the synthetic ones in the files rows and the snapshot, so a download test
	// can serve bytes the stored digest really matches.
	PrintBytes, ScanBytes []byte
}

// Signed is what SeedSigned wrote, for the assertions of a test.
type Signed struct {
	ProtocolID, SnapshotID, MeetingID, AgendaItemID uuid.UUID
	PrintCopyID, PrintFileID, ScanFileID            uuid.UUID
	DocumentID, DocumentFileID, PollRoundID         uuid.UUID
	PrintFileName, ScanFileName, DocumentFileName   string
	PrintSHA256, ScanSHA256, DocumentSHA256         string // hex
	LockedAt                                        time.Time
	// DriveIDs is every Drive file and revision id written for this protocol. The snapshot and the files
	// rows hold them (ADR-0005, ADR-0007); no response body may ever contain one.
	DriveIDs []string
}

// SeedSigned writes a signed protocol the way the lock path of board-protocol T29 leaves it, on the
// transaction tx (db.InAssociation): the working rows, the signed snapshot (domain.SignedPayload) with its
// fingerprint, the registry entry of its one decision, and a files row with Drive ids for the final PDF, the
// signed scan and one cited case document.
func SeedSigned(t testing.TB, tx db.DBTX, association uuid.UUID, spec SignedSpec) Signed {
	t.Helper()
	ctx := context.Background()
	id := func() uuid.UUID { return uuid.Must(uuid.NewV7()) }
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := tx.Exec(ctx, sql, args...); err != nil {
			t.Fatalf("governancetest: %v\n%s", err, sql)
		}
	}
	s := Signed{
		ProtocolID: id(), SnapshotID: id(), MeetingID: id(), AgendaItemID: id(),
		PrintCopyID: id(), PrintFileID: id(), ScanFileID: id(),
		DocumentID: id(), DocumentFileID: id(), PollRoundID: id(),
		PrintFileName: "protocol-signing-copy.pdf", ScanFileName: "protocol-signed-scan.pdf", DocumentFileName: "invoice-cited.pdf",
		PrintSHA256:    sha(1),
		ScanSHA256:     sha(2),
		DocumentSHA256: sha(3),
		LockedAt:       spec.MeetingDate.Add(40 * time.Hour).UTC(),
	}
	printSize, scanSize := int64(91234), int64(1834221)
	if spec.PrintBytes != nil {
		sum := sha256.Sum256(spec.PrintBytes)
		s.PrintSHA256, printSize = hex.EncodeToString(sum[:]), int64(len(spec.PrintBytes))
	}
	if spec.ScanBytes != nil {
		sum := sha256.Sum256(spec.ScanBytes)
		s.ScanSHA256, scanSize = hex.EncodeToString(sum[:]), int64(len(spec.ScanBytes))
	}
	tag := s.ProtocolID.String()
	drive := map[string][2]string{
		"print": {"gdrv-file-print-" + tag, "gdrv-rev-print-" + tag},
		"scan":  {"gdrv-file-scan-" + tag, "gdrv-rev-scan-" + tag},
		"doc":   {"gdrv-file-doc-" + tag, "gdrv-rev-doc-" + tag},
	}
	for _, k := range []string{"print", "scan", "doc"} {
		s.DriveIDs = append(s.DriveIDs, drive[k][0], drive[k][1])
	}
	heldAt := spec.MeetingDate.Add(16 * time.Hour).UTC()
	caseID, round := id(), 1
	current := spec.Number
	if spec.CurrentNumber != 0 {
		current = spec.CurrentNumber
	}

	exec(`INSERT INTO meetings (id, title, held_at, association_id, chair_board_member_id) VALUES ($1, 'Test meeting', $2, $3, $4)`,
		s.MeetingID, heldAt, association, spec.LockedBy)
	exec(`INSERT INTO protocols (id, association_id, meeting_id, state, revision, number, created_by_member_id)
		VALUES ($1, $2, $3, 'signed', 9, $4, $5)`, s.ProtocolID, association, s.MeetingID, current, spec.LockedBy)
	exec(`INSERT INTO cases (id, association_id, title, created_by_member_id) VALUES ($1, $2, 'Test case', $3)`, caseID, association, spec.LockedBy)
	file := func(fileID uuid.UUID, key, name, sum string, size int64, uploader any) {
		insertFile(t, tx, association, fileID, drive[key], name, sum, size, uploader)
	}
	file(s.PrintFileID, "print", s.PrintFileName, s.PrintSHA256, printSize, nil)
	file(s.ScanFileID, "scan", s.ScanFileName, s.ScanSHA256, scanSize, spec.LockedBy)
	file(s.DocumentFileID, "doc", s.DocumentFileName, s.DocumentSHA256, 482113, spec.LockedBy)
	exec(`INSERT INTO case_documents (id, association_id, case_id, file_id, created_by_member_id) VALUES ($1, $2, $3, $4, $5)`,
		s.DocumentID, association, caseID, s.DocumentFileID, spec.LockedBy)
	exec(`INSERT INTO agenda_items (id, association_id, protocol_id, case_id, position, created_by_member_id) VALUES ($1, $2, $3, $4, 1, $5)`,
		s.AgendaItemID, association, s.ProtocolID, caseID, spec.LockedBy)
	exec(`INSERT INTO print_copies (id, association_id, protocol_id, protocol_revision, number, file_id, requested_by_member_id)
		VALUES ($1, $2, $3, 8, $4, $5, $6)`, s.PrintCopyID, association, s.ProtocolID, spec.Number, s.PrintFileID, spec.LockedBy)
	by := spec.LockedBy
	frozen := domain.Printed{
		MeetingDate: spec.MeetingDate.Format(time.DateOnly), MeetingForm: "очна",
		Association: domain.PrintedAssociation{Name: AssociationName, Code: "00000000", Address: "вул. Тестова, 1", Email: "board@example.test"},
		Chair:       domain.PrintedMember{ID: by, FullName: MemberName},
		Board:       []domain.PrintedMember{{ID: by, FullName: MemberName}},
		Items: []domain.PrintedItem{{
			ID: s.AgendaItemID, Subject: spec.Subject,
			Report: []domain.PrintedPiece{{Text: "Доповідач: "}, {Text: MemberName + ".", Value: &domain.Fragment{Meeting: "chair"}}},
			Motion: []domain.PrintedPiece{{Text: Motion}}, Decision: []domain.PrintedPiece{{Text: Decision}},
			Cards: []domain.PrintedCard{},
		}},
	}
	voted, err := json.Marshal(frozen)
	if err != nil {
		t.Fatal(err)
	}
	exec(`INSERT INTO poll_rounds (id, association_id, protocol_id, round_number, protocol_revision, frozen, opened_by_member_id)
		VALUES ($1, $2, $3, $4, 7, $5::jsonb, $6)`, s.PollRoundID, association, s.ProtocolID, round, string(voted), by)
	printed := frozen
	printed.Finalize(spec.Number, spec.MeetingDate)

	fileRef := func(fileID uuid.UUID, key, name, sum string, size int64, uploader *uuid.UUID) domain.SignedFile {
		return domain.SignedFile{
			ID: fileID, OriginalName: name, MediaType: "application/pdf", SizeBytes: size, SHA256: sum,
			UploadedByMemberID: uploader, CreatedAt: s.LockedAt.Add(-24 * time.Hour),
			DriveFileID: drive[key][0], DriveRevisionID: drive[key][1],
		}
	}
	var note *string
	if spec.CorrectionsNote != "" {
		note = &spec.CorrectionsNote
	}
	payload := domain.SignedPayload{
		Printed: printed,
		Documents: []domain.SignedDocument{{
			ID: s.DocumentID, File: fileRef(s.DocumentFileID, "doc", s.DocumentFileName, s.DocumentSHA256, 482113, &by),
		}},
		PrintCopy: domain.SignedPrintCopy{
			ID: s.PrintCopyID, ProtocolRevision: 8, Number: spec.Number,
			File:                fileRef(s.PrintFileID, "print", s.PrintFileName, s.PrintSHA256, printSize, nil),
			RequestedByMemberID: by, CreatedAt: s.LockedAt.Add(-30 * time.Hour),
		},
		MeetingFacts: domain.SignedFacts{
			SignedScan:       fileRef(s.ScanFileID, "scan", s.ScanFileName, s.ScanSHA256, scanSize, &by),
			PresentMemberIDs: []uuid.UUID{by},
			ItemVotes:        []domain.SignedItemVotes{{AgendaItemID: s.AgendaItemID, VotesFor: 3}},

			HasHandwrittenCorrections: note != nil, CorrectionsNote: note, EnteredByMemberID: by, EnteredAt: s.LockedAt,
		},
		PollHistory: []domain.SignedPollRound{{
			ID: s.PollRoundID, RoundNumber: round, ProtocolRevision: 7, Label: PollLabel,
			OpenedByMemberID: by, CreatedAt: s.LockedAt.Add(-60 * time.Hour),
			Items: []domain.SignedPollItem{{
				AgendaItemID: s.AgendaItemID, Tally: domain.SignedPollTally{For: 1},
				Votes: []domain.SignedPollVote{{BoardMemberID: by, Choice: "for", CreatedAt: s.LockedAt.Add(-59 * time.Hour)}},
			}},
		}},
	}
	snapshot := writeSnapshot(t, tx, association, s.SnapshotID, nil, s.ProtocolID, domain.SnapshotSigned, spec.Number, spec.MeetingDate, by, payload)

	var counterparty, currency any
	if spec.Counterparty != "" {
		counterparty = spec.Counterparty
	}
	var amount any
	if spec.AmountKopiyky != nil {
		amount, currency = *spec.AmountKopiyky, "UAH"
	}
	exec(`INSERT INTO registry_entries (id, association_id, snapshot_id, agenda_item_id, number, meeting_date, subject, counterparty, amount_kopiyky, currency)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`,
		id(), association, snapshot, s.AgendaItemID, spec.Number, spec.MeetingDate, spec.Subject, counterparty, amount, currency)
	return s
}

// Correction is what SeedCorrection wrote.
type Correction struct {
	SnapshotID, ScanFileID   uuid.UUID
	ScanFileName, ScanSHA256 string
	DriveIDs                 []string // of the new scan
}

// SeedCorrection adds the version that replaces the snapshot replaces (ADR-0026): another scan, of scan's bytes
// when set, votes 2-1-0 on every item, no handwritten corrections, and the reason.
func SeedCorrection(t testing.TB, tx db.DBTX, association, replaces uuid.UUID, reason string, by uuid.UUID, scan []byte) Correction {
	t.Helper()
	var (
		protocol    uuid.UUID
		number      int
		meetingDate time.Time
		stored      []byte
		payload     domain.SignedPayload
	)
	if err := tx.QueryRow(context.Background(), `SELECT protocol_id, number, meeting_date, snapshot FROM protocol_snapshots WHERE id = $1`,
		replaces).Scan(&protocol, &number, &meetingDate, &stored); err != nil {
		t.Fatalf("governancetest: read snapshot: %v", err)
	}
	if err := json.Unmarshal(stored, &payload); err != nil {
		t.Fatal(err)
	}
	c := Correction{SnapshotID: uuid.Must(uuid.NewV7()), ScanFileID: uuid.Must(uuid.NewV7()), ScanFileName: "protocol-corrected-scan.pdf", ScanSHA256: sha(4)}
	size := int64(1834222)
	if scan != nil {
		sum := sha256.Sum256(scan)
		c.ScanSHA256, size = hex.EncodeToString(sum[:]), int64(len(scan))
	}
	drive := [2]string{"gdrv-file-scan-" + c.SnapshotID.String(), "gdrv-rev-scan-" + c.SnapshotID.String()}
	c.DriveIDs = drive[:]
	insertFile(t, tx, association, c.ScanFileID, drive, c.ScanFileName, c.ScanSHA256, size, by)

	facts := &payload.MeetingFacts
	facts.SignedScan.ID, facts.SignedScan.OriginalName = c.ScanFileID, c.ScanFileName
	facts.SignedScan.SHA256, facts.SignedScan.SizeBytes = c.ScanSHA256, size
	facts.SignedScan.DriveFileID, facts.SignedScan.DriveRevisionID = drive[0], drive[1]
	for i := range facts.ItemVotes {
		facts.ItemVotes[i].VotesFor, facts.ItemVotes[i].VotesAgainst = 2, 1
	}
	facts.HasHandwrittenCorrections, facts.CorrectionsNote, facts.EnteredByMemberID = false, nil, by
	payload.Reason = &reason
	writeSnapshot(t, tx, association, c.SnapshotID, &replaces, protocol, domain.SnapshotSigned, number, meetingDate, by, payload)
	return c
}

func insertFile(t testing.TB, tx db.DBTX, association, fileID uuid.UUID, drive [2]string, name, sum string, size int64, uploader any) {
	t.Helper()
	b, err := hex.DecodeString(sum)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(context.Background(), `INSERT INTO files
		(id, association_id, drive_file_id, drive_revision_id, sha256, size_bytes, media_type, original_name, uploaded_by_member_id)
		VALUES ($1, $2, $3, $4, $5, $6, 'application/pdf', $7, $8)`,
		fileID, association, drive[0], drive[1], b, size, name, uploader); err != nil {
		t.Fatalf("governancetest: insert file: %v", err)
	}
}

// SeedWithdrawn writes a withdrawn protocol that holds number, with its withdrawn snapshot and no registry
// entry: the registry never shows it (ADR-0007).
func SeedWithdrawn(t testing.TB, tx db.DBTX, association uuid.UUID, number int, meetingDate time.Time, by uuid.UUID) uuid.UUID {
	t.Helper()
	ctx := context.Background()
	meetingID, protocolID := uuid.Must(uuid.NewV7()), uuid.Must(uuid.NewV7())
	if _, err := tx.Exec(ctx, `INSERT INTO meetings (id, title, held_at, association_id) VALUES ($1, 'Test meeting', $2, $3)`,
		meetingID, meetingDate.Add(16*time.Hour).UTC(), association); err != nil {
		t.Fatalf("governancetest: insert meeting: %v", err)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO protocols (id, association_id, meeting_id, state, revision, number, created_by_member_id)
		VALUES ($1, $2, $3, 'withdrawn', 5, $4, $5)`, protocolID, association, meetingID, number, by); err != nil {
		t.Fatalf("governancetest: insert protocol: %v", err)
	}
	writeSnapshot(t, tx, association, uuid.Must(uuid.NewV7()), nil, protocolID, domain.SnapshotWithdrawn, number, meetingDate, by,
		map[string]any{"reason": "Не підписано на засіданні", "withdrawn_by_member_id": by.String()})
	return protocolID
}

// writeSnapshot inserts the snapshot row with the fingerprint of its canonical form.
func writeSnapshot(t testing.TB, tx db.DBTX, association, snapshotID uuid.UUID, replaces *uuid.UUID, protocolID uuid.UUID,
	kind domain.SnapshotKind, number int, meetingDate time.Time, by uuid.UUID, payload any,
) uuid.UUID {
	t.Helper()
	canonical, err := domain.SnapshotPayload(payload)
	if err != nil {
		t.Fatalf("governancetest: payload: %v", err)
	}
	snap := domain.Snapshot{
		SchemaVersion: domain.SignedSchemaVersion, Kind: kind, ProtocolID: protocolID.String(),
		Number: number, MeetingDate: meetingDate, Payload: canonical,
	}
	fp, err := snap.Fingerprint()
	if err != nil {
		t.Fatalf("governancetest: fingerprint: %v", err)
	}
	sum, err := hex.DecodeString(fp)
	if err != nil {
		t.Fatal(err)
	}
	doc, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(context.Background(), `INSERT INTO protocol_snapshots
		(id, association_id, protocol_id, replaces_snapshot_id, kind, number, meeting_date, schema_version, snapshot, fingerprint, created_by_member_id)
		VALUES ($1, $2, $3, $4, $5, $6, $7, 1, $8::jsonb, $9, $10)`,
		snapshotID, association, protocolID, replaces, string(kind), number, meetingDate, string(doc), sum, by); err != nil {
		t.Fatalf("governancetest: insert snapshot: %v", err)
	}
	return snapshotID
}

// sha is a distinct 64-hex digest per n.
func sha(n int) string {
	b := make([]byte, 32)
	for i := range b {
		b[i] = byte(n*31 + i)
	}
	return hex.EncodeToString(b)
}
