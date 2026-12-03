//go:build !windows

package player

import (
	"os"
	"path/filepath"
)

// temporaryDownloadFile keeps an unlinked file alive only while its handle is open.
func temporaryDownloadFile() (*os.File, error) {
	f, err := temporaryDownloadFileIn(os.TempDir())
	if err == nil {
		return f, nil
	}
	// The temporary directory may be gone or unwritable: the user's cache
	// directory serves the same.
	dir, dirErr := os.UserCacheDir()
	if dirErr != nil {
		return nil, err
	}
	return temporaryDownloadFileIn(filepath.Join(dir, "Yunhe"))
}

func temporaryDownloadFileIn(dir string) (*os.File, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	f, err := os.CreateTemp(dir, "lilt-audio-*.part")
	if err != nil {
		return nil, err
	}
	if err := os.Remove(f.Name()); err != nil {
		f.Close()
		return nil, err
	}
	return f, nil
}
