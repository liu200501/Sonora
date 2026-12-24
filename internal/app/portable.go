package app

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	"github.com/egoist/mygo"
)

// portableDataDir is the folder, next to the executable, that holds all of a
// production build's data: settings and sign-in state, caches, logs and the
// WebView2 profile. Nothing is written to the user's profile folders, so the
// program folder can be moved or copied anywhere as one piece.
const portableDataDir = "data"

// enablePortableMode points MyGo's directories and the libraries that read
// the system's data folders at <executable directory>/data. Development
// builds keep their usual directories so go run, the tests and the
// screenshot scenes work as before.
func enablePortableMode() error {
	if mygo.IsDev() {
		return nil
	}
	exe, err := os.Executable()
	if err != nil {
		return fmt.Errorf("portable mode: locating the executable: %w", err)
	}
	if real, err := filepath.EvalSymlinks(exe); err == nil {
		exe = real
	}
	root := filepath.Join(filepath.Dir(exe), portableDataDir)
	userDir := root
	cacheDir := filepath.Join(root, "cache")
	logsDir := filepath.Join(root, "logs")
	webviewDir := filepath.Join(root, "webview")
	for _, dir := range []string{userDir, cacheDir, logsDir, webviewDir} {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return fmt.Errorf("portable mode: creating %s: %w", dir, err)
		}
	}
	mygo.App.SetPath(mygo.PathAppData, userDir)
	mygo.App.SetPath(mygo.PathUserData, userDir)
	mygo.App.SetPath(mygo.PathCache, cacheDir)
	mygo.App.SetPath(mygo.PathLogs, logsDir)
	switch runtime.GOOS {
	case "windows":
		// Anything that asks Windows for the roaming or local app data folder
		// (the shader cache, the Qt WebEngine profile, WebView2's fallback)
		// lands inside the portable data folder too.
		_ = os.Setenv("APPDATA", userDir)
		_ = os.Setenv("LOCALAPPDATA", cacheDir)
		// WebView2 keeps its browser profile and cookies here. An absolute
		// path keeps the official loader from resolving it anywhere else.
		_ = os.Setenv("WEBVIEW2_USER_DATA_FOLDER", webviewDir)
	case "linux":
		_ = os.Setenv("XDG_CONFIG_HOME", userDir)
		_ = os.Setenv("XDG_CACHE_HOME", cacheDir)
		_ = os.Setenv("XDG_DATA_HOME", userDir)
	}
	return nil
}
