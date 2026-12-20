// Copyright 2026 The Bolero Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Boleroup sets up Bolero: it installs the compiler, the language server
// and the editor extension, and puts them on PATH.
//
// Run without arguments in a terminal, it starts an interactive setup.
// The subcommands do the same steps from scripts:
//
//	boleroup status
//	boleroup versions
//	boleroup install compiler [version]
//	boleroup install ls
//	boleroup install extension [editor...]
//	boleroup use <version>
//	boleroup uninstall compiler <version>
//	boleroup uninstall ls
//	boleroup uninstall extension [editor...]
//	boleroup path
//
// Bolero goes into ~/.bolero, or BOLEROUP_HOME if it is set.
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"

	"github.com/charmbracelet/x/term"

	"github.com/bolero-lang/boleroup/internal/home"
	"github.com/bolero-lang/boleroup/internal/install"
	"github.com/bolero-lang/boleroup/internal/release"
	"github.com/bolero-lang/boleroup/internal/tui"
)

// version is set by the release build.
var version = "devel"

const usage = `boleroup sets up Bolero: the compiler, the language server and the editor
extension.

Usage:

	boleroup                                start the interactive setup
	boleroup status                         show what is installed
	boleroup versions                       list the compiler releases
	boleroup install compiler [version]     install a compiler (the latest by
	                                        default) and make it active
	boleroup install ls                     install bolerols, the language server
	boleroup install extension [editor...]  install the VS Code extension into the
	                                        editors (all VS Code-like ones found
	                                        by default), such as code or cursor
	boleroup use <version>                  make an installed compiler active
	boleroup uninstall compiler <version>
	boleroup uninstall ls
	boleroup uninstall extension [editor...]
	boleroup path                           add Bolero to PATH
	boleroup version                        print the boleroup version

Bolero is installed into ~/.bolero, or into BOLEROUP_HOME if it is set.
GITHUB_TOKEN, if set, authenticates requests to the GitHub API.
`

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	err := run(ctx, os.Args[1:])
	stop()
	if err != nil {
		fmt.Fprintln(os.Stderr, "boleroup:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string) error {
	h, err := home.Default()
	if err != nil {
		return err
	}
	in := install.New(h, release.NewClient())
	if len(args) == 0 {
		if !term.IsTerminal(os.Stdin.Fd()) || !term.IsTerminal(os.Stdout.Fd()) {
			fmt.Print(usage)
			return nil
		}
		return tui.Run(ctx, in, version)
	}
	c := &cli{ctx: ctx, in: in, tty: term.IsTerminal(os.Stdout.Fd())}
	switch cmd, args := args[0], args[1:]; cmd {
	case "status":
		return c.status()
	case "versions":
		return c.versions()
	case "install":
		return c.install(args)
	case "use":
		return c.use(args)
	case "uninstall", "remove":
		return c.uninstall(args)
	case "path":
		return c.path()
	case "version":
		fmt.Println("boleroup", version)
		return nil
	case "help", "-h", "-help", "--help":
		fmt.Print(usage)
		return nil
	default:
		return fmt.Errorf("unknown command %q; run boleroup help", cmd)
	}
}
