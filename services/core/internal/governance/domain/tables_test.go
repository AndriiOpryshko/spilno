package domain

import (
	"encoding/json"
	"os"
	"reflect"
	"testing"
)

type tableBlock struct {
	Text  string     `json:"text,omitempty"`
	Table [][]string `json:"table,omitempty"`
}

func blocksOf(pieces []PrintedPiece) []tableBlock {
	out := []tableBlock{}
	for _, b := range SplitTables(pieces) {
		block := tableBlock{Text: joined(b.Pieces)}
		for _, row := range b.Rows {
			cells := []string{}
			for _, c := range row {
				cells = append(cells, joined(c))
			}
			block.Table = append(block.Table, cells)
		}
		out = append(out, block)
	}
	return out
}

// The same table holds the web's split.
func TestSplitTables(t *testing.T) {
	data, err := os.ReadFile("testdata/tables.json")
	if err != nil {
		t.Fatal(err)
	}
	var table []struct {
		Name      string
		Fragments []struct{ Text, Value *string }
		Blocks    []tableBlock
	}
	if err := json.Unmarshal(data, &table); err != nil || len(table) == 0 {
		t.Fatal(len(table), err)
	}
	for _, c := range table {
		var pieces []PrintedPiece
		for _, f := range c.Fragments {
			if f.Text != nil {
				pieces = append(pieces, PrintedPiece{Text: *f.Text})
				continue
			}
			pieces = append(pieces, PrintedPiece{Text: *f.Value, Value: &Fragment{Slot: "s"}})
		}
		if got := blocksOf(pieces); !reflect.DeepEqual(got, c.Blocks) {
			t.Errorf("%s: %q, want %q", c.Name, got, c.Blocks)
		}
	}
}

func TestSplitTablesKeepsMarksAndValues(t *testing.T) {
	value := &Fragment{Slot: "s"}
	got := SplitTables([]PrintedPiece{{Text: "| "}, {Text: "07.07.2025", Mark: MarkFact}, {Text: " | "}, {Text: "5", Value: value, Mark: MarkUnsure}, {Text: " |"}})
	want := []TextBlock{{Rows: [][][]PrintedPiece{{{{Text: "07.07.2025", Mark: MarkFact}}, {{Text: "5", Value: value, Mark: MarkUnsure}}}}}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("%+v", got)
	}
}

// A sum in a cell is a value like any other: stored as it is, asked to be confirmed, and its document stays.
func TestValueInACell(t *testing.T) {
	const link = "00000000-0000-0000-0000-000000000001"
	decision := []Fragment{{Text: "| Рахунок | Сума |\n| 1 | "}, {Document: link, Field: FieldTotal}, {Text: " |"}}
	_, _, texts, err := CheckWording(nil, nil, Texts{Decision: decision}, []string{link}, nil)
	if err != nil || !reflect.DeepEqual(texts.Decision, decision) {
		t.Fatalf("%+v %v", texts.Decision, err)
	}
	if !UsesDocument(texts.All(), link) {
		t.Error("the document in a cell is not used")
	}
	subject, sum := "Оплата", int64(100)
	got := BeforePDF(PDFInput{HasChair: true, Items: []PDFItem{{
		Subject: &subject, Texts: texts,
		Documents: []PDFDocument{{ID: [16]byte{15: 1}, Card: DocumentCard{State: AmountsNeedsReview, Total: Amount{Kopiyky: &sum}}}},
	}}})
	if len(got) != 1 || got[0].Kind != IssueAmountsUnconfirmed || !got[0].Blocking {
		t.Errorf("%+v", got)
	}
}

func TestBarsHideNoFact(t *testing.T) {
	texts := func(fragments ...Fragment) []string {
		var out []string
		for _, r := range (knownFacts{}).remarks(PartDecision, markedText(fragments), false) {
			out = append(out, string(r.Kind)+" "+*r.Text)
		}
		return out
	}
	sum := Fragment{Document: "d", Field: FieldTotal}
	got := texts(Fragment{Text: "| 1 234,00 |05.01.2027|\n|12| "}, sum, Fragment{Text: " | 7 |"})
	if want := []string{"nowhere 1 234,00", "nowhere 05.01.2027", "nowhere 12", "nowhere 7"}; !reflect.DeepEqual(got, want) {
		t.Errorf("%q", got)
	}
	// A number in the neighbouring cell does not change the sum, one in the same cell does.
	for _, f := range findFacts(markedText([]Fragment{{Text: "| 7 | "}, sum, {Text: " | 8 |"}}), false) {
		if f.beside {
			t.Errorf("%q is beside the sum", f.words)
		}
	}
	if f := findFacts(markedText([]Fragment{{Text: "| 7 | "}, sum, {Text: " - 8 |"}}), false); len(f) != 2 || !f[1].beside {
		t.Errorf("%+v", f)
	}
}

func TestProposalKeepsTablesWhole(t *testing.T) {
	number := "7|а\nб"
	used := &LabelledTemplate{BasisNumber: &number}
	if f, ok := fragmentOf(Piece{Kind: PieceBasisNumber}, used, nil); !ok || f.Text != "7/а б" {
		t.Errorf("%q", f.Text)
	}
	for in, want := range map[string]string{
		"| Що | Скільки |\n| а | б |":   "Доповідач: |.\n| Що | Скільки |\n| а | б |",
		"  | Що | Скільки |\n| а | б |": "Доповідач: |.\n  | Що | Скільки |\n| а | б |",
	} {
		if got := typedText(opened([]Fragment{{Text: in}})); got != want {
			t.Errorf("%q", got)
		}
	}
	got := tidy([]Fragment{{Text: "Вирішили:\n| Сума | грн |\n| "}, {Document: "d", Field: FieldTotal}, {Text: " грн  | x |\n| "},
		{Document: "d", Field: FieldNumber}, {Text: " | y |"}})
	if s := typedText(got); s != "| Сума | грн |\n| | | x |\n| | | y |" {
		t.Errorf("%q", s)
	}
}
