package app

import (
	"bytes"
	"context"
	"slices"

	"github.com/google/uuid"

	"github.com/AndriiOpryshko/spilno/services/core/internal/finance/domain"
	"github.com/AndriiOpryshko/spilno/services/core/internal/finance/ports"
)

type FundService struct {
	repo ports.FundRepository
	hold ports.HoldDocument
}

// NewFundService takes a nil hold as a library that has no documents.
func NewFundService(repo ports.FundRepository, hold ports.HoldDocument) *FundService {
	return &FundService{repo: repo, hold: hold}
}

func (s *FundService) Get(ctx context.Context) (domain.Fund, error) { return s.repo.Fund(ctx) }

// Save replaces the fund of the association in ctx and keeps the contract of its service fee in step: created,
// updated under the same id, or deleted when the fee is cleared. It runs on one transaction; broken fields come back
// as *domain.ValidationError.
func (s *FundService) Save(ctx context.Context, in domain.Fund) (domain.Fund, error) {
	f, v := in.Normalize()
	documents := []struct {
		field string
		id    *uuid.UUID
	}{{domain.FieldContractDocument, f.ContractDocumentID}, {domain.FieldAgreementDocument, f.AgreementDocumentID}}
	// Held in ascending id order, the order the document library locks them in: another order can deadlock.
	var ids []uuid.UUID
	for _, d := range documents {
		if d.id != nil {
			ids = append(ids, *d.id)
		}
	}
	slices.SortFunc(ids, func(a, b uuid.UUID) int { return bytes.Compare(a[:], b[:]) })
	found := map[uuid.UUID]bool{}
	for _, id := range ids {
		if s.hold == nil {
			break
		}
		var err error
		if found[id], err = s.hold(ctx, ports.AssociationFrom(ctx), id); err != nil {
			return domain.Fund{}, err
		}
	}
	for _, d := range documents {
		if d.id != nil && !found[*d.id] {
			v.Add(d.field, "is not a document of the library")
		}
	}
	if len(v.Fields) > 0 {
		return domain.Fund{}, v
	}

	linked, err := s.repo.LockFund(ctx)
	if err != nil {
		return domain.Fund{}, err
	}
	f.ContractID = nil
	switch {
	case f.ServiceFeeKopiyky == nil:
	case linked == nil:
		id, err := s.repo.CreateContract(ctx, f.ServiceContract())
		if err != nil {
			return domain.Fund{}, err
		}
		f.ContractID = &id
	default:
		if err := s.repo.UpdateContract(ctx, *linked, f.ServiceContract()); err != nil {
			return domain.Fund{}, err
		}
		f.ContractID = linked
	}
	if err := s.repo.SaveFund(ctx, f); err != nil {
		return domain.Fund{}, err
	}
	// After the save, which has let go of it.
	if linked != nil && f.ContractID == nil {
		if err := s.repo.DeleteContract(ctx, *linked); err != nil {
			return domain.Fund{}, err
		}
	}
	return f, nil
}
