package ports

// ExampleText takes the text of an uploaded example, tables as «|» lines (ADR-0025). An error is a
// *domain.CodedFieldsError governance.example_invalid that holds nothing of the file.
type ExampleText interface {
	Text(data []byte) (string, error)
}
