// Package library keeps the songs the listener likes and the playlists they
// made on this device, apart from any platform's account.
package library

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/egoist/mygo"

	"lilt/internal/media/qqmusic"
)

// Playlist is a local playlist: a name and the songs in it.
type Playlist struct {
	ID     int64           `json:"id"`
	Name   string          `json:"name"`
	Tracks []qqmusic.Track `json:"tracks"`
}

// Data is what the local library keeps.
type Data struct {
	Liked     []qqmusic.Track `json:"liked"`
	Playlists []Playlist      `json:"playlists"`
}

// Path is where the local library is kept.
func Path() (string, error) {
	dir, err := mygo.App.Path(mygo.PathUserData)
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "library.json"), nil
}

// Load reads the local library, or returns an empty one.
func Load() Data {
	path, err := Path()
	if err != nil {
		return Data{}
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return Data{}
	}
	var d Data
	if json.Unmarshal(b, &d) != nil {
		return Data{}
	}
	return d
}

// Save keeps the local library where it was loaded from.
func Save(d Data) error {
	path, err := Path()
	if err != nil {
		return err
	}
	b, err := json.MarshalIndent(d, "", "  ")
	if err != nil {
		return err
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, "library-*.tmp")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			os.Remove(tmpPath)
		}
	}()
	if _, err := tmp.Write(b); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpPath, path); err != nil {
		return err
	}
	cleanup = false
	return nil
}
