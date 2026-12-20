// Copyright 2026 The Bolero Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package detect

import (
	"os"
	"path/filepath"
	"runtime"
)

// knownLocations lists where an editor's command line program is installed
// when its installer does not put it on PATH.
func knownLocations(command string) []string {
	switch runtime.GOOS {
	case "darwin":
		return macLocations(command)
	case "windows":
		return windowsLocations(command)
	case "linux":
		return linuxLocations(command)
	}
	return nil
}

var macApps = map[string]string{
	"code":          "Visual Studio Code.app",
	"code-insiders": "Visual Studio Code - Insiders.app",
	"codium":        "VSCodium.app",
	"cursor":        "Cursor.app",
	"windsurf":      "Windsurf.app",
}

func macLocations(command string) []string {
	app, ok := macApps[command]
	if !ok {
		if command == "subl" {
			return []string{"/Applications/Sublime Text.app/Contents/SharedSupport/bin/subl"}
		}
		return nil
	}
	cli := filepath.Join(app, "Contents", "Resources", "app", "bin", command)
	locations := []string{filepath.Join("/Applications", cli)}
	if home, err := os.UserHomeDir(); err == nil {
		locations = append(locations, filepath.Join(home, "Applications", cli))
	}
	return locations
}

var windowsDirs = map[string][]string{
	"code":          {`Microsoft VS Code\bin`},
	"code-insiders": {`Microsoft VS Code Insiders\bin`},
	"codium":        {`VSCodium\bin`},
	"cursor":        {`cursor\resources\app\bin`},
	"windsurf":      {`Windsurf\bin`},
}

func windowsLocations(command string) []string {
	var locations []string
	for _, dir := range windowsDirs[command] {
		if local := os.Getenv("LOCALAPPDATA"); local != "" {
			locations = append(locations, filepath.Join(local, "Programs", dir, command+".cmd"))
		}
		if programs := os.Getenv("ProgramFiles"); programs != "" {
			locations = append(locations, filepath.Join(programs, dir, command+".cmd"))
		}
	}
	return locations
}

func linuxLocations(command string) []string {
	switch command {
	case "code":
		return []string{"/usr/share/code/bin/code", "/opt/visual-studio-code/bin/code", "/snap/bin/code"}
	case "codium":
		return []string{"/usr/share/codium/bin/codium", "/opt/vscodium-bin/bin/codium", "/snap/bin/codium"}
	}
	return nil
}
