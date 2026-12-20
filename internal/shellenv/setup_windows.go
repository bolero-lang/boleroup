// Copyright 2026 The Bolero Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package shellenv

import (
	"errors"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"

	"github.com/bolero-lang/boleroup/internal/home"
)

const environmentKey = `Environment`

// Setup prepends the Bolero directories to the user's Path in the
// registry, and tells running programs that the environment changed.
// It returns the settings it changed.
func Setup(h home.Home) ([]string, error) {
	k, err := registry.OpenKey(registry.CURRENT_USER, environmentKey, registry.QUERY_VALUE|registry.SET_VALUE)
	if err != nil {
		return nil, err
	}
	defer k.Close()
	path, err := userPath(k)
	if err != nil {
		return nil, err
	}
	entries := splitPath(path)
	var missing []string
	for _, dir := range h.PathDirs() {
		if !contains(entries, dir) {
			missing = append(missing, dir)
		}
	}
	if len(missing) == 0 {
		return nil, nil
	}
	if err := k.SetExpandStringValue("Path", strings.Join(append(missing, entries...), ";")); err != nil {
		return nil, err
	}
	broadcastEnvironmentChange()
	return []string{`HKEY_CURRENT_USER\Environment\Path`}, nil
}

// Configured reports whether the user's Path has the Bolero directories.
func Configured(h home.Home) bool {
	k, err := registry.OpenKey(registry.CURRENT_USER, environmentKey, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer k.Close()
	path, err := userPath(k)
	if err != nil {
		return false
	}
	entries := splitPath(path)
	for _, dir := range h.PathDirs() {
		if !contains(entries, dir) {
			return false
		}
	}
	return true
}

func userPath(k registry.Key) (string, error) {
	path, _, err := k.GetStringValue("Path")
	if errors.Is(err, registry.ErrNotExist) {
		return "", nil
	}
	return path, err
}

func splitPath(path string) []string {
	var entries []string
	for _, e := range strings.Split(path, ";") {
		if e != "" {
			entries = append(entries, e)
		}
	}
	return entries
}

func contains(entries []string, dir string) bool {
	for _, e := range entries {
		if samePath(e, dir) {
			return true
		}
	}
	return false
}

func broadcastEnvironmentChange() {
	const (
		hwndBroadcast   = 0xffff
		wmSettingChange = 0x001a
		smtoAbortIfHung = 0x0002
	)
	env, err := windows.UTF16PtrFromString("Environment")
	if err != nil {
		return
	}
	proc := windows.NewLazySystemDLL("user32.dll").NewProc("SendMessageTimeoutW")
	var result uintptr
	proc.Call(hwndBroadcast, wmSettingChange, 0, uintptr(unsafe.Pointer(env)), smtoAbortIfHung, 5000, uintptr(unsafe.Pointer(&result)))
}
