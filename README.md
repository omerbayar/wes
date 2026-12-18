# wes

A file manager and system tool that runs in your terminal.
Quick, quiet, efficient, like Wes Montgomery.

wes aims to give you one simple interface to your whole computer, easy enough
for people who have never used a terminal app before. It takes inspiration
from [Mole](https://github.com/tw93/Mole) and
[superfile](https://github.com/yorukot/superfile).

> **Status:** early development. Browsing folders and moving files to the
> Trash work today; more is on the way.

## Install

Homebrew and Scoop packages are coming. Until then, with
[Go](https://go.dev/dl/) installed:

```sh
go install github.com/omerbayar/wes@latest
```

Make sure Go's bin folder is on your `PATH` (add this line to `~/.zshrc` or
`~/.bashrc`):

```sh
export PATH="$PATH:$(go env GOPATH)/bin"
```

## Use

Run `wes` in any folder.

| Key | Action |
| --- | --- |
| `↑` `↓` (or `k` `j`) | Move |
| `→` / `Enter` (or `l`) | Open folder |
| `←` / `Backspace` (or `h`) | Go up a folder |
| `/` | Search in this folder (`Esc` clears) |
| `.` | Show or hide hidden files |
| `d` / `Delete` | Move to Trash (asks first) |
| `?` | All keys |
| `q` | Quit |

wes never deletes files: `d` moves them to your system Trash, so you can put
them back.

| | Trash support |
| --- | --- |
| macOS | ✅ Finder's Trash ("Put Back" works) |
| Linux | ✅ Desktop trash (`~/.local/share/Trash`) |
| Windows | Not yet; wes refuses rather than deleting |

## Develop

```sh
go run .          # run from source
go test ./...     # run the tests
go install .      # put your build on PATH as `wes`
```

## License

[MIT](LICENSE)
