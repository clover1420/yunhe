package player

import (
	"crypto/rand"
	"os"
	"path/filepath"
	"syscall"
)

// temporaryDownloadFile is deleted when its handle closes, including at process exit.
func temporaryDownloadFile() (*os.File, error) {
	f, err := temporaryDownloadFileIn(os.TempDir())
	if err == nil {
		return f, nil
	}
	// The temporary directory may be gone or unwritable, as after the system
	// cleans it: the user's cache directory serves the same.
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
	path := filepath.Join(dir, "lilt-audio-"+rand.Text()+".part")
	name, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return nil, err
	}
	const (
		deleteAccess      = 0x00010000
		fileDeleteOnClose = 0x04000000
	)
	handle, err := syscall.CreateFile(name, syscall.GENERIC_READ|syscall.GENERIC_WRITE|deleteAccess,
		syscall.FILE_SHARE_READ|syscall.FILE_SHARE_WRITE|syscall.FILE_SHARE_DELETE, nil,
		syscall.CREATE_NEW, syscall.FILE_ATTRIBUTE_NORMAL|fileDeleteOnClose, 0)
	if err != nil {
		return nil, &os.PathError{Op: "createtemp", Path: path, Err: err}
	}
	return os.NewFile(uintptr(handle), path), nil
}
