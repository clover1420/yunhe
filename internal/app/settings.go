package app

import (
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/egoist/mygo"

	settingspkg "lilt/internal/core/settings"
)

// settings are the listener's choices; the model and its persistence live in
// lilt/internal/core/settings while the views still live here.
type settings = settingspkg.Settings

var defaultSettings = settingspkg.Default

var loadSettings = func() settings {
	s := settingspkg.Load()
	normalizeLyrics(&s)
	return s
}

const (
	volumeBalanceOff      = settingspkg.VolumeBalanceOff
	volumeBalanceQuiet    = settingspkg.VolumeBalanceQuiet
	volumeBalanceStandard = settingspkg.VolumeBalanceStandard
	volumeBalanceHigh     = settingspkg.VolumeBalanceHigh

	progressStandard = settingspkg.ProgressStandard
	progressSmoke    = settingspkg.ProgressSmoke
	progressSquiggly = settingspkg.ProgressSquiggly

	backdropFrosted = settingspkg.BackdropFrosted
	backdropFlow    = settingspkg.BackdropFlow
	backdropFog     = settingspkg.BackdropFog
)

// oldName is the app's previous name; older NetEase data stays separate.
const oldName = "Lilt"

// moveOldData moves the user data and the song cache kept under oldName to
// the directories of the app's name, unless those hold something already:
// the login, settings and where playback was left go on. It must run before
// anything reads them.
func moveOldData() {
	previous := oldName
	if strings.HasSuffix(mygo.App.Name(), " Dev") {
		previous += " Dev"
	}
	for _, name := range []mygo.PathName{mygo.PathUserData, mygo.PathCache} {
		dir, err := mygo.App.Path(name)
		if err != nil {
			continue
		}
		moveDir(filepath.Join(filepath.Dir(dir), previous), dir)
	}
}

// moveDir moves the directory old to dir when dir is empty, as Path made
// it, and old exists.
func moveDir(old, dir string) {
	if old == dir {
		return
	}
	if entries, err := os.ReadDir(dir); err != nil || len(entries) > 0 {
		return
	}
	if _, err := os.Stat(old); err != nil {
		return
	}
	if os.Remove(dir) == nil {
		if err := os.Rename(old, dir); err != nil {
			os.MkdirAll(dir, 0o700)
		}
	}
}

// installDataDir is the folder beside the executable that keeps the user
// data, so that it stays with the installed app or the portable copy.
const installDataDir = "data"

// useInstallData keeps the user data beside the executable, where the
// installer puts the app and a portable copy runs from, instead of the
// system's per-user config directory. It must run after moveOldData, and
// before anything reads the data.
func useInstallData() {
	if runtime.GOOS == "darwin" || mygo.IsDev() {
		// A macOS bundle is signed and must not change, and under mygo dev
		// the executable is built in a temporary directory.
		return
	}
	exe, err := os.Executable()
	if err != nil {
		return
	}
	if resolved, err := filepath.EvalSymlinks(exe); err == nil {
		exe = resolved
	}
	useDataBeside(filepath.Dir(exe))
}

// useDataBeside keeps the user data in installDir/data, beside the
// executable, whenever that folder can be written: an installed app and a
// portable copy alike then keep their settings across restarts, and a
// portable copy carries them with it. A read-only folder, as an app put in
// Program Files, keeps the default per-user directory.
func useDataBeside(installDir string) {
	target := filepath.Join(installDir, installDataDir)
	if err := os.MkdirAll(target, 0o700); err != nil {
		return
	}
	probe, err := os.CreateTemp(target, ".write-check-*")
	if err != nil {
		return
	}
	probe.Close()
	os.Remove(probe.Name())

	from, err := mygo.App.Path(mygo.PathUserData)
	if err != nil || from == target {
		return
	}
	if entries, err := os.ReadDir(target); err == nil && len(entries) == 0 {
		moveData(from, target)
	}
	mygo.App.SetPath(mygo.PathUserData, target)
}

// moveData moves each entry of from into to, keeping entries to already
// has, and removes from once it is empty.
func moveData(from, to string) {
	entries, err := os.ReadDir(from)
	if err != nil {
		return
	}
	for _, entry := range entries {
		src := filepath.Join(from, entry.Name())
		dst := filepath.Join(to, entry.Name())
		if _, err := os.Lstat(dst); err == nil {
			continue
		}
		if err := os.Rename(src, dst); err != nil {
			// Another drive: copy the entry over instead.
			if err := copyEntry(src, dst); err != nil {
				continue
			}
			os.RemoveAll(src)
		}
	}
	os.Remove(from)
}

// copyEntry copies the file or directory src to dst.
func copyEntry(src, dst string) error {
	info, err := os.Stat(src)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return copyFile(src, dst, info.Mode())
	}
	if err := os.MkdirAll(dst, info.Mode().Perm()); err != nil {
		return err
	}
	entries, err := os.ReadDir(src)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		if err := copyEntry(filepath.Join(src, entry.Name()), filepath.Join(dst, entry.Name())); err != nil {
			return err
		}
	}
	return nil
}

// copyFile copies src to dst with mode.
func copyFile(src, dst string, mode os.FileMode) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, mode.Perm())
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		os.Remove(dst)
		return err
	}
	return out.Close()
}
