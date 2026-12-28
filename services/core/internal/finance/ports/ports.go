// Package ports declares what the finance context needs from the outside world.
package ports

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/AndriiOpryshko/spilno/services/core/internal/finance/domain"
)

// ContractKey is a contract's position in the newest-first listing order.
type ContractKey struct {
	CreatedAt time.Time
	ID        uuid.UUID
}

// ContractFilter narrows a contract listing; the zero value lists every contract.
type ContractFilter struct {
	// MissingUAHEquivalent keeps only the foreign-currency contracts that have
	// no hryvnia equivalent yet.
	MissingUAHEquivalent bool
}

// ContractRepository stores contracts.
type ContractRepository interface {
	// Create stores already validated terms and returns the stored contract.
	Create(ctx context.Context, terms domain.ContractTerms, eq *domain.UAHEquivalent) (domain.Contract, error)
	// SetUAHEquivalent stores the equivalent only on a contract that has none; false when nothing was updated.
	SetUAHEquivalent(ctx context.Context, id uuid.UUID, eq domain.UAHEquivalent) (domain.Contract, bool, error)
	// Get returns domain.ErrContractNotFound when no contract has the id.
	Get(ctx context.Context, id uuid.UUID) (domain.Contract, error)
	// List returns up to limit contracts that pass filter, ordered by
	// created_at, then id, both descending, starting strictly after the key
	// (from the top when nil).
	List(ctx context.Context, filter ContractFilter, after *ContractKey, limit int) ([]domain.Contract, error)
}

// FundRepository stores the one fund of the association in ctx and the contract of its service fee, on the
// transaction in ctx.
type FundRepository interface {
	// Fund returns the zero value when nothing was saved.
	Fund(ctx context.Context) (domain.Fund, error)
	// LockFund creates the fund if there is none and holds it until the transaction ends; it returns the linked
	// contract, so two saves at once cannot make two.
	LockFund(ctx context.Context) (contract *uuid.UUID, err error)
	// SaveFund replaces the fund's own values and its link; the fee and its date are the contract's.
	SaveFund(ctx context.Context, f domain.Fund) error
	CreateContract(ctx context.Context, terms domain.ContractTerms) (uuid.UUID, error)
	UpdateContract(ctx context.Context, id uuid.UUID, terms domain.ContractTerms) error
	DeleteContract(ctx context.Context, id uuid.UUID) error
}

// HoldDocument reports whether the association's library has the document, and keeps it there until the transaction
// in ctx ends.
type HoldDocument func(ctx context.Context, association, id uuid.UUID) (bool, error)

// RecordChange writes what changed between before and after to the history of changes, on the transaction in ctx.
type RecordChange func(ctx context.Context, association uuid.UUID, section, action string, before, after map[string]any) error

type associationKey struct{}

// WithAssociation scopes the repository calls made with the returned context
// to one association.
func WithAssociation(ctx context.Context, id uuid.UUID) context.Context {
	return context.WithValue(ctx, associationKey{}, id)
}

// AssociationFrom returns the association set by WithAssociation.
func AssociationFrom(ctx context.Context) uuid.UUID {
	id, _ := ctx.Value(associationKey{}).(uuid.UUID)
	return id
}
