package gdrive

import (
	"bytes"
	"net/http"
	"testing"

	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/ports"
)

var (
	roofCase = []ports.Folder{{Key: "cases", Name: "Справи"}, {Key: "case:1", Name: "2026-12-27 Ремонт покрівлі"}}
	liftCase = []ports.Folder{{Key: "cases", Name: "Справи"}, {Key: "case:2", Name: "2026-12-27 Ліфт"}}
)

func uploadTo(t *testing.T, f *Files, path []ports.Folder, name string) string {
	t.Helper()
	got, err := f.Upload(t.Context(), path, name, mediaPDF, bytes.NewReader(scan(10)))
	if err != nil {
		t.Fatalf("Upload(%s): %v", name, err)
	}
	return got.ID
}

func TestFiles_Upload_KeepsEachCaseInItsOwnFolder(t *testing.T) {
	f, d := newFiles(t)
	first := uploadTo(t, f, roofCase, "a.pdf")
	second := uploadTo(t, f, roofCase, "b.pdf")
	other := uploadTo(t, f, liftCase, "c.pdf")

	for id, want := range map[string]string{
		first:  "Справи/2026-12-27 Ремонт покрівлі/a.pdf",
		second: "Справи/2026-12-27 Ремонт покрівлі/b.pdf",
		other:  "Справи/2026-12-27 Ліфт/c.pdf",
	} {
		if got := d.path(id); got != want {
			t.Errorf("path = %q, want %q", got, want)
		}
	}
	if d.len() != 6 {
		t.Errorf("Drive holds %d items, want 3 files and 3 folders: a folder is created once", d.len())
	}
}

func TestFiles_Upload_FollowsAFolderAPersonRenamed(t *testing.T) {
	f, d := newFiles(t)
	first, _ := d.file(uploadTo(t, f, roofCase, "a.pdf"))
	d.rename(first.Parents[0], "Дах")
	if got := d.path(uploadTo(t, f, roofCase, "b.pdf")); got != "Справи/Дах/b.pdf" {
		t.Errorf("path = %q, want the renamed folder", got)
	}
}

func TestFiles_Upload_ReplacesATrashedFolder(t *testing.T) {
	f, d := newFiles(t)
	first, _ := d.file(uploadTo(t, f, roofCase, "a.pdf"))
	d.trash(first.Parents[0])
	second, _ := d.file(uploadTo(t, f, roofCase, "b.pdf"))
	if second.Parents[0] == first.Parents[0] {
		t.Error("the file went into the trashed folder")
	}
}

func TestFiles_Upload_StoresNothingWhenTheFolderCannotBeReached(t *testing.T) {
	for _, status := range []int{http.StatusNotFound, http.StatusForbidden, http.StatusServiceUnavailable} {
		f, d := newFiles(t)
		d.answerEverything(status)
		_, err := f.Upload(t.Context(), roofCase, "a.pdf", mediaPDF, bytes.NewReader(scan(10)))
		assertStorageUnavailable(t, "Upload", err)
		if d.len() != 0 {
			t.Errorf("status %d: Drive holds %d items, want none", status, d.len())
		}
	}
}
