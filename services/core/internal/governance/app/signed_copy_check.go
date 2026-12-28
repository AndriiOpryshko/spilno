package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"golang.org/x/text/unicode/norm"

	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/domain"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/ports"
	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/db"
)

// ScanCheck is what differs on a scan and what could not be read on it; both empty when it fits.
type ScanCheck struct {
	Differences []domain.ScanDifference
	Unreadable  []domain.ScanKind
}

// checkJob is one check the first step let through.
type checkJob struct {
	id, association, protocol uuid.UUID
	media                     string
	printed                   domain.Printed // what the scan is compared with
}

// SetReader wires the model that reads signed scans, nil turns the check off; call it before serving.
func (s *PollService) SetReader(reader ports.DocumentReader) { s.reader = reader }

// Check asks the model what is printed on a scan and compares it with the protocol (AC-142). It warns and changes
// nothing; only the fact of the request is kept (AC-143). A client that leaves stops the request to the model: nobody
// else would see the answer.
func (s *PollService) Check(ctx context.Context, association, protocolID uuid.UUID, scan []byte) (ScanCheck, error) {
	if s.reader == nil {
		return ScanCheck{}, &domain.DomainError{Code: domain.CodeReadingUnavailable}
	}
	detached := context.WithoutCancel(ctx)
	ctx, cancel := context.WithTimeout(ctx, readTimeout)
	defer cancel()

	job, err := s.startCheck(ctx, association, protocolID, scan)
	if err != nil {
		return ScanCheck{}, err
	}
	began := time.Now()
	answer, err := s.reader.ReadSignedCopy(ctx, job.media, scan)
	outcome := ports.ReadingOutcome{InputTokens: tokens(answer.InputTokens), OutputTokens: tokens(answer.OutputTokens)}
	switch failed, ok := errors.AsType[*ports.ReadError](err); {
	case ok:
		outcome = ports.ReadingOutcome{ErrorClass: failed.Class, InputTokens: tokens(failed.InputTokens), OutputTokens: tokens(failed.OutputTokens)}
	case err != nil:
		outcome.ErrorClass = ports.ReadProvider
	case answer.Scanned.Empty():
		outcome.ErrorClass = ports.ReadUnreadable
	}
	outcome.Duration = time.Since(began)
	s.finishCheck(detached, job, outcome)

	switch outcome.ErrorClass {
	case "":
	case ports.ReadUnreadable:
		return ScanCheck{}, &domain.DomainError{Code: domain.CodeDocumentUnreadable}
	default:
		return ScanCheck{}, modelFailed(outcome.ErrorClass)
	}
	var out ScanCheck
	// A decomposed «й» is another two letters than a composed one.
	for i := range job.printed.Items {
		job.printed.Items[i].Subject = norm.NFC.String(job.printed.Items[i].Subject)
	}
	for i := range answer.Scanned.Items {
		answer.Scanned.Items[i] = norm.NFC.String(answer.Scanned.Items[i])
	}
	out.Differences, out.Unreadable = domain.CompareScan(job.printed, answer.Scanned)
	return out, nil
}

// startCheck checks the member, the protocol, the file and the limit and records the check as started.
func (s *PollService) startCheck(ctx context.Context, association, protocolID uuid.UUID, scan []byte) (job checkJob, err error) {
	job = checkJob{id: newID(), association: association, protocol: protocolID}
	d := s.drafts
	err = db.InScope(ctx, func(ctx context.Context) error {
		by, err := d.member(ctx, association)
		if err != nil {
			return err
		}
		rec, err := d.record(ctx, association, protocolID)
		if err != nil {
			return err
		}
		if job.printed, err = s.onPaperNow(ctx, association, rec); err != nil {
			return err
		}
		if job.media, err = checkScan(scan); err != nil {
			return err
		}
		// The one limit of every request to a model, counted under its lock (AC-92).
		count, err := d.documents.LockAndCountReadings(ctx, association)
		if err != nil {
			return err
		}
		if count >= readingsPerDay {
			return &domain.DomainError{Code: domain.CodeReadingLimitReached}
		}
		return d.protocols.StartCheck(ctx, association, job.id, protocolID, s.reader.Model(), by)
	})
	return job, err
}

// onPaperNow is what the paper of the protocol says: of a signed one its snapshot, with the number it was signed
// under, else the final PDF.
func (s *PollService) onPaperNow(ctx context.Context, association uuid.UUID, rec ports.ProtocolRecord) (domain.Printed, error) {
	switch domain.ProtocolState(rec.State) {
	case domain.ProtocolReadyForSigning:
		if rec.Number != nil {
			printed, _, err := s.finalized(ctx, association, rec)
			return printed, err
		}
	case domain.ProtocolSigned:
		signed, ok, err := s.registry.SignedProtocol(ctx, association, rec.ID)
		if err != nil {
			return domain.Printed{}, err
		}
		if ok {
			var payload domain.SignedPayload
			if err := json.Unmarshal(signed.Versions[0].Payload, &payload); err != nil {
				return domain.Printed{}, fmt.Errorf("signed snapshot %s: %w", signed.Versions[0].ID, err)
			}
			return payload.Printed, nil
		}
	}
	return domain.Printed{}, &domain.DomainError{Code: domain.CodeNotReadyForSigning}
}

// finishCheck records how the check ended, detached from a client that left. The answer is worth returning either way,
// so a failure is only logged.
func (s *PollService) finishCheck(ctx context.Context, job checkJob, outcome ports.ReadingOutcome) {
	ctx, cancel := context.WithTimeout(ctx, recordTimeout)
	defer cancel()
	err := db.InScope(ctx, func(ctx context.Context) error {
		return s.drafts.protocols.FinishCheck(ctx, job.association, job.id, outcome)
	})
	class := string(outcome.ErrorClass)
	if class == "" {
		class = "succeeded"
	}
	ids := []any{"check_id", job.id, "protocol_id", job.protocol, "association_id", job.association}
	slog.InfoContext(ctx, "signed copy check finished", append(ids,
		"class", class, "duration_ms", outcome.Duration.Milliseconds(),
		"input_tokens", outcome.InputTokens, "output_tokens", outcome.OutputTokens, "model", s.reader.Model())...)
	if err != nil {
		slog.ErrorContext(ctx, "record a signed copy check failed", ids...)
	}
}
