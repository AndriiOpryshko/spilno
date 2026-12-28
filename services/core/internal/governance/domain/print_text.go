package domain

import (
	"fmt"
	"slices"
	"strings"
	"time"
)

// The words a text is printed with. They read as the web's fragmentText does: the board confirms what the page shows.

// printedDate is a calendar date as the web writes it.
const printedDate = "02.01.2006"

// presentBlank stands for who is present: known only after the meeting, so written on paper.
const presentBlank = "___"

// SlotWords is the value of a слот рішення as the page shows it; person is the name of the board member the value
// names, empty when they are not on the board. It is empty for no value, and for a sum in another currency than
// гривня: the page writes every amount with «грн».
func SlotWords(amount *int64, currency *string, date, end *time.Time, person *string, text *string) string {
	switch {
	case amount != nil:
		if currency != nil && *currency != "UAH" {
			return ""
		}
		return FormatUAH(*amount)
	case date != nil && end != nil:
		return date.Format(printedDate) + " – " + end.Format(printedDate)
	case date != nil:
		return date.Format(printedDate)
	case person != nil:
		return *person
	case text != nil:
		return *text
	}
	return ""
}

// percent writes the share of the areas, «8,00 %», rounded half up.
func (s Share) percent() string {
	hundredths := (2*s.Part*10000 + s.Whole) / (2 * s.Whole)
	return fmt.Sprintf("%d,%02d %%", hundredths/100, hundredths%100)
}

func sumWords(kopiyky int64, inWords bool) string {
	if inWords {
		return FormatUAH(kopiyky) + " (" + AmountInWords(kopiyky) + ")"
	}
	return FormatUAH(kopiyky)
}

// Pieces is a text of the item as printed, meetingDate being the calendar date and chair the головуючий's name.
// It is false when a value is missing: «___» stands in its place, marked, which the preview shows and a vote refuses.
func (it PDFItem) Pieces(fragments []Fragment, meetingDate time.Time, chair string) ([]PrintedPiece, bool) {
	out, complete := make([]PrintedPiece, 0, len(fragments)), true
	for i, f := range fragments {
		words := it.words(f, meetingDate, chair)
		if !f.isValue() {
			text := f.Text
			// The web's shownWords: after a value ending in a full stop («Приклад П. П.») a typed one is not shown.
			if i > 0 && fragments[i-1].isValue() && strings.HasSuffix(out[i-1].Text, ".") &&
				strings.HasPrefix(text, ".") && !strings.HasPrefix(text, "..") {
				text = text[1:]
			}
			out = append(out, PrintedPiece{Text: text})
			continue
		}
		piece := PrintedPiece{Text: words, Value: &f}
		if words == "" {
			piece.Text, piece.Mark, complete = Unknown, MarkUnsure, false
		}
		out = append(out, piece)
	}
	return out, complete
}

// words is what spilno puts in the place of the value f, empty when there is nothing.
func (it PDFItem) words(f Fragment, meetingDate time.Time, chair string) string {
	switch {
	case f.Slot != "":
		return it.Slots[f.Slot].Words
	case f.Meeting == "date":
		return meetingDate.Format(printedDate)
	case f.Meeting == "chair":
		return chair
	case f.Meeting == "present":
		return presentBlank
	case f.Share != nil:
		return f.Share.percent()
	case f.Computed != nil:
		if sum := ComputeSum(it.terms(f.Computed), f.Computed.Share); sum != nil {
			return sumWords(*sum, f.InWords)
		}
		return ""
	}
	i := slices.IndexFunc(it.Documents, func(d PDFDocument) bool { return strings.EqualFold(f.Document, d.linkID()) })
	if i < 0 || CardValueMissing(it.Documents[i].Card, f.Field) {
		return ""
	}
	card := it.Documents[i].Card
	switch f.Field {
	case FieldNumber:
		return *card.Number
	case FieldDate:
		return card.DocumentDate.Format(printedDate)
	case FieldCounterparty:
		return *card.Counterparty
	case FieldCounterpartyCode:
		return *card.CounterpartyCode
	}
	return sumWords(*card.amount(AmountName(f.Field)).Kopiyky, f.InWords)
}
