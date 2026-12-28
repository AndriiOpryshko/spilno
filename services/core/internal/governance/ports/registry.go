package ports

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// RegistryFilter narrows a registry search; every nil field is off and the set ones combine with AND.
type RegistryFilter struct {
	Counterparty, Subject        *string // case-insensitive "contains"
	Amount, AmountFrom, AmountTo *int64  // kopiyky; the range bounds are inclusive
	DateFrom, DateTo             *time.Time
}

// RegistryKey is a decision's position in the newest-meeting-first order.
type RegistryKey struct {
	MeetingDate time.Time // a calendar date
	ID          uuid.UUID // the registry entry
}

// RegistryDecision is one registry_entries row: a decision of a signed protocol.
type RegistryDecision struct {
	Key           RegistryKey
	ProtocolID    uuid.UUID
	AgendaItemID  uuid.UUID
	Number        int // the current one
	PaperNumber   int // on the signed paper
	Subject       string
	Counterparty  *string
	AmountKopiyky *int64
	Currency      *string
}

// SignedProtocol is a signed protocol: its current number and its versions, never none.
type SignedProtocol struct {
	ProtocolID uuid.UUID
	Number     int
	Versions   []SignedSnapshot // the current one, which nothing replaces, first
}

// SignedSnapshot is one signed protocol_snapshots row.
type SignedSnapshot struct {
	ID          uuid.UUID
	PaperNumber int
	MeetingDate time.Time // a calendar date
	// Payload is the stored domain.SignedPayload; it still holds storage ids that never leave the API.
	Payload []byte
}

// RegistryReader reads the реєстр протоколів on the transaction in ctx (db.InAssociation).
type RegistryReader interface {
	// Search returns up to limit decisions matching the filter, newest meeting first, strictly after
	// the key (from the top when nil).
	Search(ctx context.Context, association uuid.UUID, f RegistryFilter, after *RegistryKey, limit int) ([]RegistryDecision, error)
	// SignedProtocol returns the signed protocol; false when it has no signed snapshot (unknown or withdrawn).
	SignedProtocol(ctx context.Context, association, protocol uuid.UUID) (SignedProtocol, bool, error)
}
