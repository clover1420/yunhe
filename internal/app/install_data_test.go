package app

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo"
)

// The user data moves beside the executable when it is writable, keeping
// the settings that were in the default directory.
func TestInstallDataMovesDefaultData(t *testing.T) {
	t.Cleanup(func() { mygo.App.SetPath(mygo.PathUserData, "") })
	root := t.TempDir()
	from := filepath.Join(root, "config", mygo.App.Name())
	if err := os.MkdirAll(filepath.Join(from, "qqmusic-session.d"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(from, "settings.json"), []byte(`{"volume":0.42}`), 0o600); err != nil {
		t.Fatal(err)
	}
	session := []byte("login")
	if err := os.WriteFile(filepath.Join(from, "qqmusic-session.d", "abcd"), session, 0o600); err != nil {
		t.Fatal(err)
	}
	mygo.App.SetPath(mygo.PathUserData, from)

	install := filepath.Join(root, "Programs", mygo.App.Name())
	if err := os.MkdirAll(install, 0o755); err != nil {
		t.Fatal(err)
	}
	// As the installer leaves it.
	if err := os.WriteFile(filepath.Join(install, "Uninstall.exe"), nil, 0o755); err != nil {
		t.Fatal(err)
	}
	useDataBeside(install)

	dir, err := mygo.App.Path(mygo.PathUserData)
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(install, installDataDir); dir != want {
		t.Fatalf("user data at %s, want %s", dir, want)
	}
	if got := loadSettings().Volume; got != 0.42 {
		t.Fatalf("restored volume = %v", got)
	}
	if b, err := os.ReadFile(filepath.Join(dir, "qqmusic-session.d", "abcd")); err != nil || string(b) != string(session) {
		t.Fatalf("migrated session = %q, %v", b, err)
	}
	if _, err := os.Stat(from); !os.IsNotExist(err) {
		t.Fatalf("default directory left behind: %v", err)
	}
}

// A folder that is not an installed app, as a build's output, keeps the
// data in the default directory: a rebuild replaces it whole.
func TestInstallDataIgnoresBuildDirectory(t *testing.T) {
	t.Cleanup(func() { mygo.App.SetPath(mygo.PathUserData, "") })
	root := t.TempDir()
	from := filepath.Join(root, "config", mygo.App.Name())
	if err := os.MkdirAll(from, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(from, "settings.json"), []byte(`{"volume":0.42}`), 0o600); err != nil {
		t.Fatal(err)
	}
	mygo.App.SetPath(mygo.PathUserData, from)

	build := filepath.Join(root, "build", "windows-amd64")
	if err := os.MkdirAll(build, 0o755); err != nil {
		t.Fatal(err)
	}
	useDataBeside(build)

	dir, err := mygo.App.Path(mygo.PathUserData)
	if err != nil || dir != from {
		t.Fatalf("user data at %q, want %q (%v)", dir, from, err)
	}
	if _, err := os.Stat(filepath.Join(build, installDataDir)); !os.IsNotExist(err) {
		t.Fatalf("a data folder was made beside the build: %v", err)
	}
}

func TestInstallDataKeepsExistingData(t *testing.T) {
	t.Cleanup(func() { mygo.App.SetPath(mygo.PathUserData, "") })
	root := t.TempDir()
	from := filepath.Join(root, "config", mygo.App.Name())
	if err := os.MkdirAll(from, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(from, "settings.json"), []byte(`{"volume":0.42}`), 0o600); err != nil {
		t.Fatal(err)
	}
	mygo.App.SetPath(mygo.PathUserData, from)

	install := filepath.Join(root, "Programs", mygo.App.Name())
	if err := os.MkdirAll(install, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(install, "Uninstall.exe"), nil, 0o755); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(install, installDataDir)
	if err := os.MkdirAll(target, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(target, "settings.json"), []byte(`{"volume":0.1}`), 0o600); err != nil {
		t.Fatal(err)
	}
	useDataBeside(install)

	if got := loadSettings().Volume; got != 0.1 {
		t.Fatalf("volume = %v, want the data beside the executable", got)
	}
	if _, err := os.Stat(filepath.Join(from, "settings.json")); err != nil {
		t.Fatalf("default data changed: %v", err)
	}
}
