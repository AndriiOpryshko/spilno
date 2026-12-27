package main

import (
	"bytes"
	"os"
	"os/exec"
	"testing"

	"github.com/AndriiOpryshko/spilno/services/core/internal/governance"
)

// The test binary serves the PDF subcommand through main, as the api binary does.
func TestMain(m *testing.M) {
	if len(os.Args) > 1 && os.Args[1] == governance.PDFCommand {
		main()
	}
	os.Exit(m.Run())
}

// The subcommand answers without any configuration and, about a file it cannot read, says nothing.
func TestPDFSubcommandNeedsNothingAndSaysNothing(t *testing.T) {
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	child := exec.Command(self, governance.PDFCommand, "count")
	child.Env = []string{}
	child.Stdin = bytes.NewReader([]byte("%PDF-1.7\nSECRET-BYTES"))
	child.Stdout, child.Stderr = &out, &errOut
	if err := child.Run(); err == nil || child.ProcessState.ExitCode() != 1 {
		t.Errorf("run = %v, want exit 1", err)
	}
	if out.Len() != 0 || errOut.Len() != 0 {
		t.Errorf("printed %q and %q", out.String(), errOut.String())
	}
}
