package store

import (
	"errors"
	"fmt"
	"mime"
	"os"
	"path/filepath"

	"github.com/acikyer/firca/host/internal/protocol"
)

var extensions = map[string]string{
	"image/png": "png", "image/jpeg": "jpg", "image/webp": "webp", "image/gif": "gif",
	"text/plain": "txt", "application/pdf": "pdf", "application/json": "json",
}

func extensionFor(mimeType string) string {
	if ext, ok := extensions[mimeType]; ok {
		return ext
	}
	if exts, err := mime.ExtensionsByType(mimeType); err == nil && len(exts) > 0 {
		return exts[0][1:]
	}
	return "bin"
}

type pendingFile struct {
	kind string
	file protocol.File
}

// writeFiles stores the files of one request; a failure removes everything written so far.
func (s *Store) writeFiles(requestID string, files []pendingFile) (stored []StoredFile, err error) {
	root := filepath.Join(s.filesDir(), requestID)
	defer func() {
		if err != nil {
			err = errors.Join(err, os.RemoveAll(root))
		}
	}()
	for _, pf := range files {
		id, err := newUUID()
		if err != nil {
			return nil, err
		}
		dir := filepath.Join(root, pf.kind)
		if err := os.MkdirAll(dir, dirMode); err != nil {
			return nil, fmt.Errorf("create attachment directory: %w", err)
		}
		path := filepath.Join(dir, id+"."+extensionFor(pf.file.Mime))
		if err := os.WriteFile(path, pf.file.Data, fileMode); err != nil {
			return nil, fmt.Errorf("write attachment: %w", err)
		}
		stored = append(stored, StoredFile{Kind: pf.kind, Name: pf.file.Name, Mime: pf.file.Mime, Path: path})
	}
	return stored, nil
}

// removeRequestFiles deletes the attachment directory of the given requests.
func (s *Store) removeRequestFiles(ids []string) error {
	var errs []error
	for _, id := range ids {
		if err := os.RemoveAll(filepath.Join(s.filesDir(), id)); err != nil {
			errs = append(errs, fmt.Errorf("remove attachments of %s: %w", id, err))
		}
	}
	return errors.Join(errs...)
}
