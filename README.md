# boleroup

boleroup sets up [Bolero](https://bolero-lang.github.io) on Linux, Mac and
Windows. It is one binary that finds the Bolero and Go toolchains and the
editors installed on the computer, and installs:

* the **compiler**, the `bolero` and `bolerofmt` commands, in as many
  versions as you like, one of them active;
* the **language server**, `bolerols`;
* the **extension** for Visual Studio Code and editors built on it (VS Code
  Insiders, VSCodium, Cursor, Windsurf).

It also detects Neovim, Vim, Emacs, Helix, Zed and Sublime Text, which have no
Bolero extension yet and can use `bolerols` as their language server.

## Install

Download the binary for your system from the
[latest release](https://github.com/bolero-lang/boleroup/releases/latest)
and run it. On Linux AMD64:

```sh
curl -fLo boleroup https://github.com/bolero-lang/boleroup/releases/latest/download/boleroup-linux-amd64
chmod +x boleroup
./boleroup
```

On Windows, in PowerShell:

```powershell
Invoke-WebRequest -OutFile boleroup.exe https://github.com/bolero-lang/boleroup/releases/latest/download/boleroup-windows-amd64.exe
.\boleroup.exe
```

The binaries are `boleroup-<os>-<arch>`, for `linux`, `darwin` and `windows`
on `amd64` and `arm64`, with `.exe` on Windows. `SHA256SUMS` in the release
lists their checksums.

## Use

In a terminal, `boleroup` starts an interactive setup. Move with the arrow
keys, and press Enter on a row to install, update or remove what it shows.
Setting up PATH also copies boleroup next to `bolerols`, so it is on PATH
afterwards.

The same steps work from scripts:

```
boleroup status                         show what is installed
boleroup versions                       list the compiler releases
boleroup install compiler [version]     install a compiler and make it active
boleroup install ls                     install bolerols
boleroup install extension [editor...]  install the extension (into every
                                        VS Code-like editor by default)
boleroup use <version>                  make an installed compiler active
boleroup uninstall compiler <version>
boleroup uninstall ls
boleroup uninstall extension [editor...]
boleroup path                           add Bolero to PATH
```

Editors are named by their command: `code`, `code-insiders`, `codium`,
`cursor` or `windsurf`.

## Where things go

Everything goes into `~/.bolero` (`%USERPROFILE%\.bolero` on Windows), or into
the directory named by `BOLEROUP_HOME`:

```
bin/                   bolerols and boleroup
toolchains/<version>/  one compiler per version, such as go1.27.5-ab577786a0d2
current                link to the active compiler
env                    PATH setup for sh-like shells
state.json             what boleroup installed
```

`boleroup path` puts `bin` and `current/bin` on PATH:

* On Linux and Mac it writes `env` and sources it from `~/.profile`,
  `~/.bashrc` (and `~/.bash_profile` if it exists) and `~/.zshenv`. For fish
  it writes `~/.config/fish/conf.d/bolero.fish`.
* On Windows it adds both directories to the user's `Path` in the registry.
  `current` is a directory junction, which needs no administrator rights.

Removing `~/.bolero`, and the line that sources `env` from the shell profiles,
uninstalls everything.

## Releases it installs

boleroup reads releases through the GitHub API. `GITHUB_TOKEN`, if set,
authenticates those requests, which raises the API's rate limit.
`BOLEROUP_GITHUB_API` replaces the API's address, for mirrors.

Every download is checked against the `SHA256SUMS` asset of its release. A
release without `SHA256SUMS`, or an asset missing from it, is refused.

| Component | Repository | Tags | Assets |
|---|---|---|---|
| Compiler | [`ubavic/bolero`](https://github.com/ubavic/bolero/releases) | `go1.27.5-<commit>`, on every push to `main` | `bolero-<os>-<arch>.tar.gz`, `.zip` on Windows, holding a `go/` directory |
| Language server | [`bolero-lang/tools`](https://github.com/bolero-lang/tools/releases) | `bolerols/v0.25.<run>`, on every push to `gopls-release-branch.0.25` | `bolerols-<os>-<arch>`, `.exe` on Windows |
| Extension | [`bolero-lang/vscode`](https://github.com/bolero-lang/vscode/releases) | `vX.Y.Z`, pushed by hand, matching `package.json` | one `*.vsix` |

boleroup shows the version after a `name/` prefix: `bolerols/v0.25.3` is
v0.25.3.

## Develop

boleroup is plain Go and needs Go 1.26 or newer. The interface is written with
[Bubble Tea](https://github.com/charmbracelet/bubbletea).

```sh
go test ./...
go run .
```

The tests use a fake GitHub server and fake editors, so they need no network.
Pushing a `vX.Y.Z` tag publishes a release (`.github/workflows/release.yml`).
