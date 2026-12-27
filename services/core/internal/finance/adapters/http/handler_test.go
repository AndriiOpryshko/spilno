package http_test

import (
	"context"
	"testing"

	"github.com/google/uuid"

	financehttp "github.com/AndriiOpryshko/spilno/services/core/internal/finance/adapters/http"
	"github.com/AndriiOpryshko/spilno/services/core/internal/finance/adapters/http/gen"
)

// Issue #70 AC-5, review finding: an unknown uah_equivalent that bypasses the
// request validator is 422 naming the parameter, never the unfiltered list.
// The handler has no service: answering before the read is part of the check.
func TestListContractsRefusesUnknownUahEquivalentWithoutTheValidator(t *testing.T) {
	h := financehttp.NewHandler(nil, nil)
	for _, v := range []string{"present", "MISSING", ""} {
		f := gen.ListContractsParamsUahEquivalent(v)
		resp, err := h.ListContracts(context.Background(), gen.ListContractsRequestObject{
			AssociationId: uuid.New(),
			Params:        gen.ListContractsParams{UahEquivalent: &f},
		})
		if err != nil {
			t.Fatalf("%q: err = %v", v, err)
		}
		p, ok := resp.(gen.ListContracts422ApplicationProblemPlusJSONResponse)
		if !ok {
			t.Fatalf("%q: answer = %T, want 422", v, resp)
		}
		if p.Errors == nil || len(*p.Errors) != 1 || (*p.Errors)[0].Pointer != "/query/uah_equivalent" {
			t.Errorf("%q: errors = %+v, want one at /query/uah_equivalent", v, p.Errors)
		}
	}
}
