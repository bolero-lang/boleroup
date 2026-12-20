// Copyright 2026 The Bolero Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"text/tabwriter"

	"github.com/bolero-lang/boleroup/internal/detect"
	"github.com/bolero-lang/boleroup/internal/install"
	"github.com/bolero-lang/boleroup/internal/release"
	"github.com/bolero-lang/boleroup/internal/shellenv"
)

type cli struct {
	ctx context.Context
	in  *install.Installer
	tty bool
}

func (c *cli) status() error {
	s, err := c.in.Status()
	if err != nil {
		return err
	}
	report := detect.Run(c.ctx)
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintf(w, "Bolero home\t%s\n", c.in.Home.Root)
	switch {
	case s.Active != "":
		fmt.Fprintf(w, "Compiler\t%s (active)\n", s.Active)
	case len(s.Toolchains) > 0:
		fmt.Fprintf(w, "Compiler\tnone active\n")
	default:
		fmt.Fprintf(w, "Compiler\tnot installed\n")
	}
	for _, v := range s.Toolchains {
		if v != s.Active {
			fmt.Fprintf(w, "\t%s\n", v)
		}
	}
	if report.Bolero.Found() {
		fmt.Fprintf(w, "bolero on PATH\t%s (%s)\n", report.Bolero.Path, report.Bolero.Version)
	}
	ls := s.LanguageServer
	if ls == "" {
		ls = "not installed"
	}
	fmt.Fprintf(w, "Language server\t%s\n", ls)
	if report.LanguageServer.Found() {
		fmt.Fprintf(w, "bolerols on PATH\t%s\n", report.LanguageServer.Path)
	}
	fmt.Fprintf(w, "PATH\t%s\n", pathStatus(c.in))
	if report.Go.Found() {
		fmt.Fprintf(w, "Go\t%s (%s)\n", report.Go.Version, report.Go.Path)
	} else {
		fmt.Fprintf(w, "Go\tnot found\n")
	}
	if len(report.Editors) == 0 {
		fmt.Fprintf(w, "Editors\tnone found\n")
	}
	for i, e := range report.Editors {
		label := ""
		if i == 0 {
			label = "Editors"
		}
		fmt.Fprintf(w, "%s\t%s %s\t%s\n", label, e.Name, e.Version, extensionStatus(e))
	}
	return w.Flush()
}

func pathStatus(in *install.Installer) string {
	for _, dir := range in.Home.PathDirs() {
		if !shellenv.OnPath(dir) {
			if shellenv.Configured(in.Home) {
				return "set up; open a new terminal"
			}
			return "not set up; run boleroup path"
		}
	}
	return "set up"
}

func extensionStatus(e detect.Editor) string {
	switch {
	case !e.SupportsExtension:
		return "no extension; use bolerols as its language server"
	case e.Err != nil:
		return "cannot list extensions: " + e.Err.Error()
	case e.Extension != "":
		return "extension " + e.Extension
	}
	return "extension not installed"
}

func (c *cli) versions() error {
	rels, err := c.in.Client.Releases(c.ctx, install.CompilerRepo, 30)
	if err != nil {
		return err
	}
	s, err := c.in.Status()
	if err != nil {
		return err
	}
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	for i, rel := range rels {
		v := release.Version(rel.Tag)
		var tags []string
		if i == 0 {
			tags = append(tags, "latest")
		}
		if s.IsInstalled(v) {
			tags = append(tags, "installed")
		}
		if v == s.Active {
			tags = append(tags, "active")
		}
		fmt.Fprintf(w, "%s\t%s\t%s\n", v, rel.Published.Local().Format("2006-01-02 15:04"), strings.Join(tags, ", "))
	}
	return w.Flush()
}

func (c *cli) install(args []string) error {
	if len(args) == 0 {
		return errors.New("usage: boleroup install compiler [version] | ls | extension [editor...]")
	}
	what, args := args[0], args[1:]
	switch component(what) {
	case "compiler":
		if len(args) > 1 {
			return errors.New("usage: boleroup install compiler [version]")
		}
		rel, err := c.compilerRelease(args)
		if err != nil {
			return err
		}
		v, err := c.in.InstallCompiler(c.ctx, rel, c.progress())
		if err != nil {
			return err
		}
		fmt.Printf("Bolero %s is installed and active.\n", v)
		return c.pathHint()
	case "ls":
		rel, err := c.in.Client.Latest(c.ctx, install.LanguageServerRepo)
		if err != nil {
			return err
		}
		if err := c.in.InstallLanguageServer(c.ctx, rel, c.progress()); err != nil {
			return err
		}
		fmt.Printf("bolerols %s is installed in %s.\n", release.Version(rel.Tag), c.in.Home.Bin())
		return c.pathHint()
	case "extension":
		editors, err := c.editors(args)
		if err != nil {
			return err
		}
		rel, err := c.in.Client.Latest(c.ctx, install.ExtensionRepo)
		if err != nil {
			return err
		}
		if err := c.in.InstallExtension(c.ctx, rel, editors, c.progress()); err != nil {
			return err
		}
		fmt.Printf("The Bolero extension %s is installed in %s.\n", install.ExtensionVersion(rel), editorNames(editors))
		return nil
	}
	return fmt.Errorf("cannot install %q: choose compiler, ls or extension", what)
}

func (c *cli) compilerRelease(args []string) (*release.Release, error) {
	if len(args) == 0 {
		return c.in.Client.Latest(c.ctx, install.CompilerRepo)
	}
	want := release.Version(args[0])
	rels, err := c.in.Client.Releases(c.ctx, install.CompilerRepo, 100)
	if err != nil {
		return nil, err
	}
	for i := range rels {
		if release.Version(rels[i].Tag) == want {
			return &rels[i], nil
		}
	}
	return nil, fmt.Errorf("no compiler release %s; run boleroup versions to list them", want)
}

func (c *cli) use(args []string) error {
	if len(args) != 1 {
		return errors.New("usage: boleroup use <version>")
	}
	if err := c.in.UseCompiler(args[0]); err != nil {
		return err
	}
	fmt.Printf("Bolero %s is active.\n", release.Version(args[0]))
	return nil
}

func (c *cli) uninstall(args []string) error {
	if len(args) == 0 {
		return errors.New("usage: boleroup uninstall compiler <version> | ls | extension [editor...]")
	}
	what, args := args[0], args[1:]
	switch component(what) {
	case "compiler":
		if len(args) != 1 {
			return errors.New("usage: boleroup uninstall compiler <version>")
		}
		if err := c.in.RemoveCompiler(args[0]); err != nil {
			return err
		}
		fmt.Printf("Removed Bolero %s.\n", release.Version(args[0]))
		return nil
	case "ls":
		if err := c.in.RemoveLanguageServer(); err != nil {
			return err
		}
		fmt.Println("Removed bolerols.")
		return nil
	case "extension":
		editors, err := c.editors(args)
		if err != nil {
			return err
		}
		var errs []error
		for _, e := range editors {
			if err := install.UninstallExtension(c.ctx, e); err != nil {
				errs = append(errs, err)
			} else {
				fmt.Printf("Uninstalled the Bolero extension from %s.\n", e.Name)
			}
		}
		return errors.Join(errs...)
	}
	return fmt.Errorf("cannot uninstall %q: choose compiler, ls or extension", what)
}

func (c *cli) path() error {
	copied, err := c.in.InstallSelf()
	if err != nil {
		return fmt.Errorf("copying boleroup into %s: %w", c.in.Home.Bin(), err)
	}
	if copied {
		fmt.Printf("Copied boleroup into %s.\n", c.in.Home.Bin())
	}
	changed, err := shellenv.Setup(c.in.Home)
	if err != nil {
		return err
	}
	for _, f := range changed {
		fmt.Printf("Updated %s.\n", f)
	}
	fmt.Printf("%s are on PATH in new terminals.\n", strings.Join(c.in.Home.PathDirs(), " and "))
	return nil
}

func (c *cli) pathHint() error {
	if !shellenv.Configured(c.in.Home) {
		fmt.Println("Run boleroup path to put Bolero on PATH.")
	}
	return nil
}

// component returns the canonical name of a component argument.
func component(name string) string {
	switch strings.ToLower(name) {
	case "compiler", "bolero", "toolchain":
		return "compiler"
	case "ls", "bolerols", "language-server", "lsp":
		return "ls"
	case "extension", "ext", "vscode":
		return "extension"
	}
	return name
}

// editors returns the VS Code-like editors named by args, or all found.
func (c *cli) editors(args []string) ([]detect.Editor, error) {
	var supported []detect.Editor
	for _, e := range detect.Editors(c.ctx) {
		if e.SupportsExtension {
			supported = append(supported, e)
		}
	}
	if len(args) == 0 {
		if len(supported) == 0 {
			return nil, errors.New("found no editor that runs VS Code extensions")
		}
		return supported, nil
	}
	var chosen []detect.Editor
	for _, arg := range args {
		i := -1
		for j, e := range supported {
			if strings.EqualFold(arg, e.Command) || strings.EqualFold(arg, e.Name) {
				i = j
			}
		}
		if i < 0 {
			return nil, fmt.Errorf("found no editor %q that runs VS Code extensions; found: %s", arg, editorNames(supported))
		}
		chosen = append(chosen, supported[i])
	}
	return chosen, nil
}

func editorNames(editors []detect.Editor) string {
	if len(editors) == 0 {
		return "none"
	}
	var names []string
	for _, e := range editors {
		names = append(names, e.Name+" ("+e.Command+")")
	}
	return strings.Join(names, ", ")
}

// progress prints each step, and download progress on a terminal.
func (c *cli) progress() install.Progress {
	last, percent, open := "", -1, false
	return func(step string, done, total int64) {
		if step != last {
			if open {
				fmt.Println()
				open = false
			}
			fmt.Println(step + "…")
			last, percent = step, -1
		}
		if !c.tty || total <= 0 {
			return
		}
		p := int(min(done, total) * 100 / total)
		if p == percent {
			return
		}
		percent, open = p, true
		fmt.Printf("\r  %3d%%  %.1f / %.1f MB", p, float64(done)/(1<<20), float64(total)/(1<<20))
		if p == 100 {
			fmt.Println()
			open = false
		}
	}
}
