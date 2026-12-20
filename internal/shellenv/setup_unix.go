// Copyright 2026 The Bolero Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build !windows

package shellenv

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/bolero-lang/boleroup/internal/home"
)

// Setup writes h.Root/env, a script that adds the Bolero directories to
// PATH, and sources it from the profiles of the installed shells. Fish
// gets its own script in conf.d. It returns the files it changed.
func Setup(h home.Home) ([]string, error) {
	var changed []string
	env := envScript(h)
	if err := os.WriteFile(env, []byte(shScript(h.PathDirs())), 0o644); err != nil {
		return nil, err
	}
	line := sourceLine(env)
	for _, profile := range shProfiles() {
		ok, err := appendLine(profile, line)
		if err != nil {
			return changed, err
		}
		if ok {
			changed = append(changed, profile)
		}
	}
	if fish := fishScriptPath(); fish != "" {
		if err := os.MkdirAll(filepath.Dir(fish), 0o755); err != nil {
			return changed, err
		}
		if err := os.WriteFile(fish, []byte(fishScript(h.PathDirs())), 0o644); err != nil {
			return changed, err
		}
		changed = append(changed, fish)
	}
	return changed, nil
}

// Configured reports whether Setup has run.
func Configured(h home.Home) bool {
	line := sourceLine(envScript(h))
	for _, profile := range shProfiles() {
		if data, err := os.ReadFile(profile); err == nil && bytes.Contains(data, []byte(line)) {
			return true
		}
	}
	return false
}

func envScript(h home.Home) string { return filepath.Join(h.Root, "env") }

func sourceLine(env string) string { return ". " + shQuote(env) }

func shScript(dirs []string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# Bolero, set up by boleroup.\n")
	fmt.Fprintf(&b, "case \":${PATH}:\" in\n")
	fmt.Fprintf(&b, "    *:%s:*) ;;\n", shQuote(dirs[0]))
	fmt.Fprintf(&b, "    *) export PATH=")
	for _, d := range dirs {
		fmt.Fprintf(&b, "%s:", shQuote(d))
	}
	fmt.Fprintf(&b, "\"$PATH\" ;;\nesac\n")
	return b.String()
}

func fishScript(dirs []string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# Bolero, set up by boleroup.\n")
	fmt.Fprintf(&b, "if not contains -- %s $PATH\n", shQuote(dirs[0]))
	fmt.Fprintf(&b, "    set -gx PATH")
	for _, d := range dirs {
		fmt.Fprintf(&b, " %s", shQuote(d))
	}
	fmt.Fprintf(&b, " $PATH\nend\n")
	return b.String()
}

// shQuote quotes s for sh and fish.
func shQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// shProfiles lists the startup files of the sh-like shells on this
// computer. ~/.profile is always included, because login sessions read it.
func shProfiles() []string {
	userHome, err := os.UserHomeDir()
	if err != nil {
		return nil
	}
	profiles := []string{filepath.Join(userHome, ".profile")}
	if hasShell("bash") {
		profiles = append(profiles, filepath.Join(userHome, ".bashrc"))
		for _, name := range []string{".bash_profile", ".bash_login"} {
			if p := filepath.Join(userHome, name); exists(p) {
				profiles = append(profiles, p)
				break
			}
		}
	}
	if hasShell("zsh") {
		dir := os.Getenv("ZDOTDIR")
		if dir == "" {
			dir = userHome
		}
		profiles = append(profiles, filepath.Join(dir, ".zshenv"))
	}
	return profiles
}

func fishScriptPath() string {
	if !hasShell("fish") {
		return ""
	}
	dir := os.Getenv("XDG_CONFIG_HOME")
	if dir == "" {
		userHome, err := os.UserHomeDir()
		if err != nil {
			return ""
		}
		dir = filepath.Join(userHome, ".config")
	}
	return filepath.Join(dir, "fish", "conf.d", "bolero.fish")
}

func hasShell(name string) bool {
	_, err := exec.LookPath(name)
	return err == nil || filepath.Base(os.Getenv("SHELL")) == name
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// appendLine adds line to the end of file unless the file has it already.
// It reports whether it changed the file.
func appendLine(file, line string) (bool, error) {
	data, err := os.ReadFile(file)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return false, err
	}
	if bytes.Contains(data, []byte(line)) {
		return false, nil
	}
	var add []byte
	if len(data) > 0 && !bytes.HasSuffix(data, []byte("\n")) {
		add = append(add, '\n')
	}
	add = append(add, line+"\n"...)
	f, err := os.OpenFile(file, os.O_WRONLY|os.O_APPEND|os.O_CREATE, 0o644)
	if err != nil {
		return false, err
	}
	if _, err := f.Write(add); err != nil {
		f.Close()
		return false, err
	}
	return true, f.Close()
}
