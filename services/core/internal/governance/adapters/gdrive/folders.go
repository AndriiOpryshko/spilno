package gdrive

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"

	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/domain"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/ports"
)

const (
	folderMimeType = "application/vnd.google-apps.folder"
	// folderKey is the private app property that holds ports.Folder.Key: a person may rename the folder.
	folderKey = "spilnoKey"
)

// folder returns the id of the folder at the end of path, creating what is missing. Two first uploads at the same
// moment may create two folders; the older one is used from then on.
func (f *Files) folder(ctx context.Context, path []ports.Folder) (string, error) {
	parent := f.cfg.FolderID
	for _, step := range path {
		id, err := f.findFolder(ctx, parent, step.Key)
		if err == nil && id == "" {
			id, err = f.createFolder(ctx, parent, step)
		}
		if errors.Is(err, ports.ErrFileNotFound) {
			// The parent itself is gone: there is nowhere to store, which is not «no such file» to the caller.
			return "", &domain.DomainError{Code: domain.CodeStorageUnavailable}
		}
		if err != nil {
			return "", err
		}
		parent = id
	}
	return parent, nil
}

// maxDepth bounds Locate's walk up; spilno makes two levels of folders.
const maxDepth = 10

// Locate reads the name and walks up the parents to the association's folder. A parent that cannot be seen or has
// no key of ours ends the path: a person moved the file there.
func (f *Files) Locate(ctx context.Context, id string) (string, []ports.Folder, error) {
	file, err := f.entry(ctx, id)
	if err != nil {
		return "", nil, err
	}
	var path []ports.Folder
	for dir := file; len(dir.Parents) > 0 && dir.Parents[0] != f.cfg.FolderID && len(path) < maxDepth; {
		parent := dir.Parents[0]
		dir, err = f.entry(ctx, parent)
		if errors.Is(err, ports.ErrFileNotFound) {
			break
		}
		if err != nil {
			return "", nil, err
		}
		key := dir.AppProperties[folderKey]
		if key == "" {
			break
		}
		path = append([]ports.Folder{{Key: key, Name: dir.Name}}, path...)
	}
	return file.Name, path, nil
}

// entry is what Locate reads of a file or a folder.
func (f *Files) entry(ctx context.Context, id string) (fileResource, error) {
	var out fileResource
	resp, err := f.send(ctx, http.MethodGet, f.fileURL(id)+"?fields="+url.QueryEscape("name,parents,appProperties"), "", nil)
	if err != nil {
		return out, err
	}
	err = readJSON(ctx, resp, &out)
	return out, err
}

// findFolder returns the oldest live folder with the key in parent, "" when there is none. Keys are spilno's own
// words and ids, never a person's text, so they need no escaping in the search.
func (f *Files) findFolder(ctx context.Context, parent, key string) (string, error) {
	q := url.Values{
		"q": {fmt.Sprintf("mimeType = '%s' and trashed = false and '%s' in parents and appProperties has { key='%s' and value='%s' }",
			folderMimeType, parent, folderKey, key)},
		"orderBy": {"createdTime"},
		"fields":  {"files(id)"},
	}
	resp, err := f.send(ctx, http.MethodGet, f.cfg.APIURL+"/files?"+q.Encode(), "", nil)
	if err != nil {
		return "", err
	}
	var list struct {
		Files []struct {
			ID string `json:"id"`
		} `json:"files"`
	}
	if err := readJSON(ctx, resp, &list); err != nil {
		return "", err
	}
	if len(list.Files) == 0 {
		return "", nil
	}
	return list.Files[0].ID, nil
}

func (f *Files) createFolder(ctx context.Context, parent string, step ports.Folder) (string, error) {
	meta, err := json.Marshal(map[string]any{
		"name": step.Name, "mimeType": folderMimeType, "parents": []string{parent},
		"appProperties": map[string]string{folderKey: step.Key},
	})
	if err != nil {
		return "", fmt.Errorf("gdrive: encode the folder: %w", err)
	}
	resp, err := f.send(ctx, http.MethodPost, f.cfg.APIURL+"/files?fields=id", jsonContentType, bytes.NewReader(meta))
	if err != nil {
		return "", err
	}
	var created struct {
		ID string `json:"id"`
	}
	if err := readJSON(ctx, resp, &created); err != nil {
		return "", err
	}
	if created.ID == "" {
		return "", answerError(resp, "the answer lacks the folder id")
	}
	return created.ID, nil
}

// maxAnswer bounds a JSON answer; the bytes of a file are not read here.
const maxAnswer = 1 << 20

// readJSON decodes a 2xx answer into out and closes it.
func readJSON(ctx context.Context, resp *http.Response, out any) error {
	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxAnswer))
	_ = resp.Body.Close()
	if err != nil {
		return unreachable(ctx, resp.Request)
	}
	if err := json.Unmarshal(raw, out); err != nil {
		return answerError(resp, "the answer is not what was asked: "+err.Error())
	}
	return nil
}

// TrashFolder moves the folder at the end of path to the trash, then those of files that are not in it. The files
// inside are not trashed one by one: a person who restores the folder gets them back with it.
func (f *Files) TrashFolder(ctx context.Context, path []ports.Folder, files []string) error {
	id := f.cfg.FolderID
	for _, step := range path {
		var err error
		if id, err = f.findFolder(ctx, id, step.Key); err != nil && !errors.Is(err, ports.ErrFileNotFound) {
			return err
		}
		if id == "" {
			break
		}
	}
	if id != "" && len(path) > 0 {
		if err := f.trash(ctx, id); err != nil {
			return err
		}
	}
	for _, file := range files {
		st, err := f.Stat(ctx, file)
		if errors.Is(err, ports.ErrFileNotFound) || (err == nil && st.Trashed) {
			continue
		}
		if err != nil {
			return err
		}
		if err := f.trash(ctx, file); err != nil {
			return err
		}
	}
	return nil
}

func (f *Files) trash(ctx context.Context, id string) error {
	err := f.patch(ctx, id, map[string]any{"trashed": true})
	if errors.Is(err, ports.ErrFileNotFound) {
		return nil
	}
	return err
}
