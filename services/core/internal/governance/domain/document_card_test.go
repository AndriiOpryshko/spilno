package domain

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"time"
	"unicode/utf8"
)

var (
	cardMember = [16]byte{1}
	cardTime   = time.Date(2027, 1, 8, 10, 0, 0, 0, time.UTC)
)

func kop(v int64) *int64 { return &v }

func str(v string) *string { return &v }

func amounts(net, vat, total *int64) DocumentCard {
	return DocumentCard{Net: Amount{Kopiyky: net}, VAT: Amount{Kopiyky: vat}, Total: Amount{Kopiyky: total}}
}

// AC-49, AC-50: the state of a saved card by which amounts are present and confirmed.
func TestDocumentCardAmountsState(t *testing.T) {
	for _, tc := range []struct {
		name    string
		card    DocumentCard
		confirm []AmountName
		want    AmountsState
	}{
		{"no amounts", amounts(nil, nil, nil), nil, AmountsNone},
		{"nothing confirmed", amounts(kop(100), kop(20), kop(120)), nil, AmountsNeedsReview},
		{"partially confirmed", amounts(kop(100), kop(20), kop(120)), []AmountName{AmountNet, AmountTotal}, AmountsNeedsReview},
		{"all confirmed and equal", amounts(kop(100), kop(20), kop(120)), []AmountName{AmountNet, AmountVAT, AmountTotal}, AmountsConfirmed},
		{"one kopiyka off", amounts(kop(100), kop(20), kop(121)), []AmountName{AmountNet, AmountVAT, AmountTotal}, AmountsNeedsReview},
		{"one missing is not compared", amounts(kop(100), nil, kop(999)), []AmountName{AmountNet, AmountTotal}, AmountsConfirmed},
		{"zero is an amount", amounts(nil, kop(0), nil), []AmountName{AmountVAT}, AmountsConfirmed},
	} {
		t.Run(tc.name, func(t *testing.T) {
			card, err := DocumentCard{}.Save(tc.card)
			if err != nil {
				t.Fatal(err)
			}
			for _, name := range tc.confirm {
				var changed bool
				if card, changed, err = card.Confirm(name, cardMember, cardTime); err != nil || !changed {
					t.Fatalf("confirm %s: changed = %v, err = %v", name, changed, err)
				}
			}
			if card.State != tc.want || card.Revision != 1+len(tc.confirm) {
				t.Errorf("state = %s revision = %d, want %s %d", card.State, card.Revision, tc.want, 1+len(tc.confirm))
			}
		})
	}
}

// AC-49: a confirmation stays while its amount is unchanged, is dropped when it changes, and is never taken from the
// input; confirming again keeps the first one.
func TestDocumentCardConfirmationIsCarriedOrDropped(t *testing.T) {
	card, _ := DocumentCard{}.Save(amounts(kop(100), kop(20), kop(120)))
	for _, name := range []AmountName{AmountNet, AmountVAT, AmountTotal} {
		card, _, _ = card.Confirm(name, cardMember, cardTime)
	}
	again, changed, err := card.Confirm(AmountNet, [16]byte{2}, cardTime.Add(time.Hour))
	if err != nil || changed || *again.Net.ConfirmedBy != cardMember || again.Revision != card.Revision {
		t.Errorf("second confirm: changed = %v, err = %v, by = %v, want the card unchanged", changed, err, again.Net.ConfirmedBy)
	}
	in := amounts(kop(100), kop(21), nil)
	in.VAT.ConfirmedBy, in.VAT.ConfirmedAt = &cardMember, &cardTime
	next, err := card.Save(in)
	if err != nil {
		t.Fatal(err)
	}
	if next.Net.ConfirmedBy == nil || !next.Net.ConfirmedAt.Equal(cardTime) {
		t.Error("unchanged net lost its confirmation")
	}
	if next.VAT.ConfirmedBy != nil || next.VAT.ConfirmedAt != nil || next.Total.ConfirmedBy != nil || next.Total.Kopiyky != nil {
		t.Errorf("vat = %+v total = %+v, want both unconfirmed", next.VAT, next.Total)
	}
	var fields *CodedFieldsError
	if _, _, err := next.Confirm(AmountTotal, cardMember, cardTime); !errors.As(err, &fields) || !slices.Equal(fields.Pointers(), []string{"/amount"}) {
		t.Errorf("confirm of an empty amount = %v, want /amount", err)
	}
}

// AC-48: every broken field is named at once; text is trimmed and blank is empty.
func TestDocumentCardLimits(t *testing.T) {
	long := func(n int) *string { return str(strings.Repeat("я", n)) }
	in := amounts(kop(-1), kop(MaxAmountKopiyky+1), kop(-5))
	in.Number, in.Counterparty, in.Subject, in.DueText, in.Description = long(101), long(201), long(501), long(201), long(2001)
	_, err := DocumentCard{}.Save(in)
	var fields *CodedFieldsError
	want := []string{"/number", "/counterparty", "/subject", "/due_text", "/description", "/net_kopiyky", "/vat_kopiyky", "/total_kopiyky"}
	if !errors.As(err, &fields) || !slices.Equal(fields.Pointers(), want) {
		t.Fatalf("err = %v, want every field %v", err, want)
	}

	ok := amounts(kop(0), kop(MaxAmountKopiyky), nil)
	ok.Number, ok.Counterparty, ok.Subject = str("  "+strings.Repeat("я", 100)+" "), str("   "), long(500)
	ok.DueText, ok.Description = long(200), long(2000)
	got, err := DocumentCard{}.Save(ok)
	if err != nil {
		t.Fatal(err)
	}
	if utf8.RuneCountInString(*got.Number) != 100 || got.Counterparty != nil {
		t.Errorf("number = %q counterparty = %v, want trimmed and nil", *got.Number, got.Counterparty)
	}
	nul := DocumentCard{Description: str("a\x00b")}
	if _, err := (DocumentCard{}).Save(nul); !errors.As(err, &fields) || !slices.Equal(fields.Pointers(), []string{"/description"}) {
		t.Errorf("NUL = %v, want /description", err)
	}
}

// AC-47: the card of a new version keeps the descriptive fields only.
func TestDocumentCardNewVersion(t *testing.T) {
	in := amounts(kop(100), kop(20), kop(120))
	in.Kind, in.Number, in.Counterparty = str("estimate"), str("14"), str("ТОВ Приклад-Сервіс")
	in.CounterpartyCode = str("12345678")
	in.Subject, in.DueText, in.Description, in.DocumentDate = str("насос"), str("10 днів"), str("опис"), &cardTime
	card, _ := DocumentCard{}.Save(in)
	card, _, _ = card.Confirm(AmountNet, cardMember, cardTime)

	got := card.NewVersion(nil)
	want := DocumentCard{Revision: 1, Kind: card.Kind, Number: card.Number, Counterparty: card.Counterparty,
		CounterpartyCode: card.CounterpartyCode,
		Subject:          card.Subject, DueText: card.DueText, Description: card.Description, State: AmountsNoCard}
	if got != want {
		t.Errorf("new version = %+v, want %+v", got, want)
	}
}

func TestDocumentCardConfirmAll(t *testing.T) {
	other, later := [16]byte{2}, cardTime.Add(time.Hour)
	for _, c := range []struct {
		name            string
		net, vat, total *int64
		already         []AmountName
		changed         bool
		state           AmountsState
	}{
		{"all three", kop(100), kop(20), kop(120), nil, true, AmountsConfirmed},
		{"the rest keeps who confirmed first", kop(100), kop(20), kop(120), []AmountName{AmountNet}, true, AmountsConfirmed},
		{"one present", nil, nil, kop(120), nil, true, AmountsConfirmed},
		{"a sum that does not add up", kop(100), kop(21), kop(120), nil, true, AmountsNeedsReview},
		{"nothing left", nil, nil, kop(120), []AmountName{AmountTotal}, false, AmountsConfirmed},
	} {
		card, _ := DocumentCard{}.Save(amounts(c.net, c.vat, c.total))
		for _, name := range c.already {
			card, _, _ = card.Confirm(name, cardMember, cardTime)
		}
		next, changed, err := card.Confirm("all", other, later)
		want := card.Revision
		if c.changed {
			want++
		}
		if err != nil || changed != c.changed || next.Revision != want || next.State != c.state {
			t.Errorf("%s: changed = %v revision = %d state = %s err = %v", c.name, changed, next.Revision, next.State, err)
		}
		for i, a := range []Amount{next.Net, next.VAT, next.Total} {
			before := []Amount{card.Net, card.VAT, card.Total}[i]
			switch {
			case a.Kopiyky == nil:
				if a.ConfirmedBy != nil {
					t.Errorf("%s: an empty amount is confirmed", c.name)
				}
			case before.ConfirmedBy != nil:
				if *a.ConfirmedBy != cardMember || !a.ConfirmedAt.Equal(cardTime) {
					t.Errorf("%s: an earlier confirmation changed", c.name)
				}
			case a.ConfirmedBy == nil || *a.ConfirmedBy != other || !a.ConfirmedAt.Equal(later):
				t.Errorf("%s: amount %d = %+v, want confirmed now", c.name, i, a)
			}
		}
	}
	empty, _ := DocumentCard{}.Save(amounts(nil, nil, nil))
	var fields *CodedFieldsError
	if _, _, err := empty.Confirm("all", cardMember, cardTime); !errors.As(err, &fields) || !slices.Equal(fields.Pointers(), []string{"/amount"}) {
		t.Errorf("no amounts = %v, want /amount", err)
	}
}

// AC-96: exactly eight ASCII digits, and the refused value is in no answer.
func TestDocumentCardCounterpartyCode(t *testing.T) {
	for in, want := range map[string]string{" 01234567 ": "01234567", "   ": ""} {
		got, err := DocumentCard{}.Save(DocumentCard{CounterpartyCode: str(in)})
		if err != nil || (got.CounterpartyCode == nil) != (want == "") || got.CounterpartyCode != nil && *got.CounterpartyCode != want {
			t.Errorf("%q: %v %v", in, got.CounterpartyCode, err)
		}
	}
	for _, in := range []string{"1234567", "123456789", "1234567890", "12345678901234", "1234567a", "１２３４５６７８", "1234 5678"} {
		_, err := DocumentCard{}.Save(DocumentCard{CounterpartyCode: str(in)})
		var fields *CodedFieldsError
		if !errors.As(err, &fields) || !slices.Equal(fields.Pointers(), []string{"/counterparty_code"}) {
			t.Errorf("%q: %v", in, err)
			continue
		}
		detail := fields.Fields[0].Detail
		if strings.Contains(detail, in) || strings.Contains(err.Error(), in) || strings.Contains(detail, "tax number") != (in == "1234567890") {
			t.Errorf("%q: detail %q", in, detail)
		}
	}
}
