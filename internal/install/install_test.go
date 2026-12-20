// Copyright 2026 The Bolero Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package install_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/bolero-lang/boleroup/internal/archive/archivetest"
	"github.com/bolero-lang/boleroup/internal/detect"
	"github.com/bolero-lang/boleroup/internal/fakegh"
	"github.com/bolero-lang/boleroup/internal/home"
	"github.com/bolero-lang/boleroup/internal/install"
	"github.com/bolero-lang/boleroup/internal/release"
)

const (
	tag1 = "go1.27.5-1111111111111111111111111111111111111111"
	tag2 = "go1.27.5-2222222222222222222222222222222222222222"
	v1   = "go1.27.5-111111111111"
	v2   = "go1.27.5-222222222222"
)

// publishCompiler publishes a toolchain whose bolero prints tag.
func publishCompiler(t *testing.T, gh *fakegh.Server, tag string) {
	name := install.CompilerAsset(runtime.GOOS, runtime.GOARCH)
	gh.Publish(install.CompilerRepo, tag, map[string][]byte{
		name: archivetest.Bytes(t, name, []archivetest.File{
			{Name: "go/bin/" + home.Exe("bolero"), Data: tag, Mode: 0o755},
			{Name: "go/VERSION", Data: tag, Mode: 0o644},
		}),
	})
}

func newInstaller(t *testing.T) (*install.Installer, *fakegh.Server) {
	gh := fakegh.New(t)
	return install.New(home.Home{Root: filepath.Join(t.TempDir(), ".bolero")}, gh.Client()), gh
}

func latest(t *testing.T, in *install.Installer, repo string) *release.Release {
	t.Helper()
	rel, err := in.Client.Latest(context.Background(), repo)
	if err != nil {
		t.Fatal(err)
	}
	return rel
}

// activeTag reads the active toolchain through the current link, as the
// toolchain on PATH would be found.
func activeTag(t *testing.T, in *install.Installer) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(in.Home.CurrentBin(), home.Exe("bolero")))
	if err != nil {
		return ""
	}
	return string(data)
}

func TestCompiler(t *testing.T) {
	ctx := context.Background()
	in, gh := newInstaller(t)
	publishCompiler(t, gh, tag1)

	var steps []string
	v, err := in.InstallCompiler(ctx, latest(t, in, install.CompilerRepo), func(step string, _, _ int64) {
		if len(steps) == 0 || steps[len(steps)-1] != step {
			steps = append(steps, step)
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	if v != v1 || activeTag(t, in) != tag1 {
		t.Fatalf("after installing %s: version %s, active %q", tag1, v, activeTag(t, in))
	}
	if len(steps) != 3 || !strings.HasPrefix(steps[0], "Downloading") || !strings.HasPrefix(steps[1], "Unpacking") {
		t.Errorf("steps = %q", steps)
	}

	publishCompiler(t, gh, tag2)
	if _, err := in.InstallCompiler(ctx, latest(t, in, install.CompilerRepo), nil); err != nil {
		t.Fatal(err)
	}
	s, err := in.Status()
	if err != nil {
		t.Fatal(err)
	}
	if s.Active != v2 || len(s.Toolchains) != 2 || activeTag(t, in) != tag2 {
		t.Fatalf("after installing %s: status %+v, active %q", tag2, s, activeTag(t, in))
	}

	if err := in.UseCompiler(tag1); err != nil {
		t.Fatal(err)
	}
	if activeTag(t, in) != tag1 {
		t.Errorf("after use %s: active %q", tag1, activeTag(t, in))
	}
	if err := in.UseCompiler("go1.0"); err == nil {
		t.Error("UseCompiler of a version that is not installed succeeded")
	}

	if err := in.RemoveCompiler(v1); err != nil {
		t.Fatal(err)
	}
	if s, _ := in.Status(); s.Active != "" || len(s.Toolchains) != 1 || s.Toolchains[0] != v2 {
		t.Errorf("after removing the active version: status %+v", s)
	}
	if entries, _ := os.ReadDir(in.Home.Tmp()); len(entries) != 0 {
		t.Errorf("tmp holds %v", entries)
	}
}

func TestCompilerUnsupported(t *testing.T) {
	in, gh := newInstaller(t)
	publishCompiler(t, gh, tag1)
	in.GOOS, in.GOARCH = "plan9", "386"
	_, err := in.InstallCompiler(context.Background(), latest(t, in, install.CompilerRepo), nil)
	if !errors.Is(err, install.ErrUnsupported) {
		t.Errorf("InstallCompiler for plan9/386: err = %v, want ErrUnsupported", err)
	}
}

func TestLanguageServer(t *testing.T) {
	ctx := context.Background()
	in, gh := newInstaller(t)
	name := install.LanguageServerAsset(runtime.GOOS, runtime.GOARCH)
	for _, v := range []string{"v0.25.1", "v0.25.2"} {
		tag := "bolerols/" + v
		gh.Publish(install.LanguageServerRepo, tag, map[string][]byte{name: []byte("bolerols " + tag)})
		if err := in.InstallLanguageServer(ctx, latest(t, in, install.LanguageServerRepo), nil); err != nil {
			t.Fatal(err)
		}
		data, err := os.ReadFile(in.LanguageServerPath())
		if err != nil || string(data) != "bolerols "+tag {
			t.Fatalf("bolerols = %q, %v", data, err)
		}
		if s, _ := in.Status(); s.LanguageServer != v {
			t.Errorf("status reports bolerols %q, want %s", s.LanguageServer, v)
		}
	}
	if err := in.RemoveLanguageServer(); err != nil {
		t.Fatal(err)
	}
	if s, _ := in.Status(); s.LanguageServer != "" {
		t.Errorf("after removal, status reports bolerols %q", s.LanguageServer)
	}
}

func TestExtension(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the fake editor is a shell script")
	}
	ctx := context.Background()
	in, gh := newInstaller(t)
	gh.Publish(install.ExtensionRepo, "v0.60.0", map[string][]byte{"bolero-0.60.0.vsix": []byte("vsix")})

	dir := t.TempDir()
	log := filepath.Join(dir, "log")
	cli := filepath.Join(dir, "code")
	script := "#!/bin/sh\nprintf '%s\\n' \"$*\" >> " + log + "\n" +
		"case \"$2\" in *.vsix) cat \"$2\" >> " + log + "; echo >> " + log + ";; esac\n"
	if err := os.WriteFile(cli, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	editor := detect.Editor{Name: "Fake Code", Command: "code", Path: cli, SupportsExtension: true}

	rel := latest(t, in, install.ExtensionRepo)
	if v := install.ExtensionVersion(rel); v != "0.60.0" {
		t.Errorf("ExtensionVersion = %q", v)
	}
	if err := in.InstallExtension(ctx, rel, []detect.Editor{editor}, nil); err != nil {
		t.Fatal(err)
	}
	if err := install.UninstallExtension(ctx, editor); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(log)
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	if len(lines) != 3 ||
		!strings.HasPrefix(lines[0], "--install-extension ") || !strings.HasSuffix(lines[0], "/bolero-0.60.0.vsix --force") ||
		lines[1] != "vsix" ||
		lines[2] != "--uninstall-extension "+detect.ExtensionID {
		t.Errorf("editor calls:\n%s", data)
	}

	vim := detect.Editor{Name: "Vim", Path: cli}
	if err := in.InstallExtension(ctx, rel, []detect.Editor{vim}, nil); err == nil {
		t.Error("installed the extension into an editor without extension support")
	}
}
