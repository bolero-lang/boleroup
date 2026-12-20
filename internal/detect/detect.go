// Copyright 2026 The Bolero Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package detect finds the toolchains and editors installed on the computer.
package detect

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"strings"
	"sync"
	"time"
)

// commandTimeout bounds every command detection runs. Editor command lines
// start a whole Electron runtime, which can take a few seconds.
const commandTimeout = 20 * time.Second

// Tool is a command found on PATH.
type Tool struct {
	Path    string // "" if not found
	Version string // first line of its version output
	Err     error  // why the version could not be read
}

// Found reports whether the command is on PATH.
func (t Tool) Found() bool { return t.Path != "" }

// Report is everything detection found.
type Report struct {
	Bolero         Tool
	LanguageServer Tool
	Go             Tool
	Editors        []Editor
}

// Run detects the toolchains and editors.
func Run(ctx context.Context) Report {
	var r Report
	var wg sync.WaitGroup
	wg.Go(func() { r.Bolero = lookTool(ctx, "bolero", "version") })
	wg.Go(func() { r.LanguageServer = lookTool(ctx, "bolerols", "version") })
	wg.Go(func() { r.Go = lookTool(ctx, "go", "version") })
	wg.Go(func() { r.Editors = Editors(ctx) })
	wg.Wait()
	return r
}

func lookTool(ctx context.Context, name string, args ...string) Tool {
	path, err := exec.LookPath(name)
	if err != nil {
		return Tool{}
	}
	t := Tool{Path: path}
	out, err := run(ctx, path, args...)
	t.Version, t.Err = firstLine(out), err
	return t
}

// run runs a command and returns its standard output.
func run(ctx context.Context, path string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, commandTimeout)
	defer cancel()
	var stdout, stderr bytes.Buffer
	cmd := exec.CommandContext(ctx, path, args...)
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		if msg := firstLine(stderr.String()); msg != "" {
			return stdout.String(), fmt.Errorf("%v: %s", err, msg)
		}
		return stdout.String(), err
	}
	return stdout.String(), nil
}

func firstLine(s string) string {
	line, _, _ := strings.Cut(strings.TrimSpace(s), "\n")
	return strings.TrimSpace(line)
}
