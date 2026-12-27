package governance_test

import (
	"os"
	"testing"

	"github.com/AndriiOpryshko/spilno/services/core/internal/governance"
)

// The cutter runs its own binary to parse a PDF: here that is the test binary.
func TestMain(m *testing.M) {
	if len(os.Args) > 1 && os.Args[1] == governance.PDFCommand {
		os.Exit(governance.RunPDFCommand(os.Args[2:]))
	}
	os.Exit(m.Run())
}
