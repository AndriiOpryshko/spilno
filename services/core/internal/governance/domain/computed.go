package domain

import "math/big"

// Computed is a sum of card sums, plus or minus, and optionally the share of the result (AC-85, AC-86).
type Computed struct {
	Terms []ComputedTerm `json:"terms"`
	Share *Share         `json:"share"` // null on the wire for none
}

// ComputedTerm is one sum of a card of a document of the item.
type ComputedTerm struct {
	Document string    `json:"document"` // id of the link
	Field    TextField `json:"field"`    // net, vat or total
	Sign     string    `json:"sign"`     // plus or minus
}

// Share is the area of the building over that of all buildings, in hundredths of a square metre.
type Share struct {
	Part  int64 `json:"part"`
	Whole int64 `json:"whole"`
}

const (
	maxComputedTerms = 20
	maxArea          = 99999999999
)

func (s Share) broken() string {
	if s.Part < 1 || s.Part > s.Whole || s.Whole > maxArea {
		return "must be a part of a whole area"
	}
	return ""
}

func (c Computed) broken(linked func(string) bool) string {
	if len(c.Terms) < 1 || len(c.Terms) > maxComputedTerms {
		return "must add up from 1 to 20 sums"
	}
	for _, t := range c.Terms {
		switch {
		case !linked(t.Document):
			return "names no document of this item"
		case t.Field != FieldNet && t.Field != FieldVAT && t.Field != FieldTotal:
			return "names no sum of a document card"
		case t.Sign != "plus" && t.Sign != "minus":
			return "names no sign"
		}
	}
	if c.Share != nil {
		return c.Share.broken()
	}
	return ""
}

// SumTerm is a term with the sum its card holds now, nil when it holds none.
type SumTerm struct {
	Kopiyky *int64
	Sign    string
}

// ComputeSum adds the terms up and takes the share, rounding half up to a kopiyka once, at the end. It is nil when
// a term is missing or the result is not positive. The web computes the same: testdata/computed_sums.json.
func ComputeSum(terms []SumTerm, share *Share) *int64 {
	sum := new(big.Int)
	for _, t := range terms {
		if t.Kopiyky == nil {
			return nil
		}
		v := big.NewInt(*t.Kopiyky)
		if t.Sign == "minus" {
			v.Neg(v)
		}
		sum.Add(sum, v)
	}
	if sum.Sign() <= 0 {
		return nil
	}
	if share != nil {
		// round_half_up(sum*part/whole) = (2*sum*part + whole) / (2*whole) for a positive sum.
		whole := big.NewInt(share.Whole)
		sum.Mul(sum, big.NewInt(2*share.Part)).Add(sum, whole).Quo(sum, whole.Lsh(whole, 1))
	}
	if sum.Sign() <= 0 {
		return nil
	}
	out := sum.Int64()
	return &out
}
