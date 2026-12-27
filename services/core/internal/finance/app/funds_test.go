package app

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/AndriiOpryshko/spilno/services/core/internal/finance/domain"
)

// The documents are held in the order the library locks them, whatever fields they are in; errors keep field order.
func TestFundSaveHoldsDocumentsInIDOrder(t *testing.T) {
	low, high := uuid.UUID{1}, uuid.UUID{2}
	var held []uuid.UUID
	s := NewFundService(nil, func(_ context.Context, _, id uuid.UUID) (bool, error) {
		held = append(held, id)
		return false, nil
	})
	_, err := s.Save(t.Context(), domain.Fund{ContractDocumentID: &high, AgreementDocumentID: &low})
	if want := []uuid.UUID{low, high}; !slices.Equal(held, want) {
		t.Errorf("held = %v, want %v", held, want)
	}
	var v *domain.ValidationError
	if !errors.As(err, &v) || len(v.Fields) != 2 || v.Fields[0].Field != domain.FieldContractDocument ||
		v.Fields[1].Field != domain.FieldAgreementDocument {
		t.Errorf("err = %v, want both document fields in field order", err)
	}
}
